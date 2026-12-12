package gatewayproxy

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"

	clusterv3 "github.com/envoyproxy/go-control-plane/envoy/config/cluster/v3"
	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	endpointv3 "github.com/envoyproxy/go-control-plane/envoy/config/endpoint/v3"
	listenerv3 "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	upstreamhttpv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/upstreams/http/v3"
	discoveryv3 "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	"github.com/envoyproxy/go-control-plane/pkg/cache/types"
	cachev3 "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	resourcev3 "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	serverv3 "github.com/envoyproxy/go-control-plane/pkg/server/v3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/encoding"
	grpcproto "google.golang.org/grpc/encoding/proto"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
)

// cpkCluster is a backend cluster as cloud-provider-kind v0.10.0 builds it
// (translateBackendRefToCluster): a name, a 5 s connect timeout, STATIC
// discovery on the Service's ClusterIP, and nothing else.
func cpkCluster() *clusterv3.Cluster {
	return &clusterv3.Cluster{
		Name:                 "default_web_8080",
		ConnectTimeout:       durationpb.New(5 * time.Second),
		ClusterDiscoveryType: &clusterv3.Cluster_Type{Type: clusterv3.Cluster_STATIC},
		LoadAssignment: &endpointv3.ClusterLoadAssignment{
			ClusterName: "default_web_8080",
			Endpoints: []*endpointv3.LocalityLbEndpoints{{
				LbEndpoints: []*endpointv3.LbEndpoint{{
					HostIdentifier: &endpointv3.LbEndpoint_Endpoint{Endpoint: &endpointv3.Endpoint{
						Address: &corev3.Address{Address: &corev3.Address_SocketAddress{SocketAddress: &corev3.SocketAddress{
							Address:       "10.96.0.10",
							PortSpecifier: &corev3.SocketAddress_PortValue{PortValue: 8080},
						}}},
					}},
				}},
			}},
		},
	}
}

// cpkRouteConfiguration is a route configuration as cloud-provider-kind
// v0.10.0 builds it: one per listener port, no retry policy anywhere.
func cpkRouteConfiguration() *routev3.RouteConfiguration {
	return &routev3.RouteConfiguration{
		Name:                     "route-80",
		IgnorePortInHostMatching: true,
		VirtualHosts: []*routev3.VirtualHost{{
			Name:    "web",
			Domains: []string{"web.example.test"},
			Routes: []*routev3.Route{{
				Match: &routev3.RouteMatch{PathSpecifier: &routev3.RouteMatch_Prefix{Prefix: "/"}},
				Action: &routev3.Route_Route{Route: &routev3.RouteAction{
					ClusterSpecifier: &routev3.RouteAction_Cluster{Cluster: "default_web_8080"},
				}},
			}},
		}},
	}
}

func httpOptions(t *testing.T, c *clusterv3.Cluster) *upstreamhttpv3.HttpProtocolOptions {
	t.Helper()
	packed, ok := c.GetTypedExtensionProtocolOptions()[httpProtocolOptionsKey]
	if !ok {
		t.Fatalf("cluster %s has no %s", c.GetName(), httpProtocolOptionsKey)
	}
	opts := &upstreamhttpv3.HttpProtocolOptions{}
	if err := packed.UnmarshalTo(opts); err != nil {
		t.Fatalf("decoding %s: %v", httpProtocolOptionsKey, err)
	}
	return opts
}

// The values below are the fix, pinned literally so that changing a constant
// in the package fails here. The idle timeout has to stay below the shortest
// keep-alive among the backends a Gateway fronts: 30 s for the Jetty-based
// APIs measured behind gck's Gateway, 5 s for Node.js, uvicorn and Apache
// httpd defaults.
const (
	wantIdleTimeout = 4 * time.Second
	wantRetries     = 2
)

var wantRetriedMethods = []string{"GET", "HEAD", "OPTIONS"}

func assertIdleTimeoutCluster(t *testing.T, got *clusterv3.Cluster) {
	t.Helper()
	opts := httpOptions(t, got)
	if d := opts.GetCommonHttpProtocolOptions().GetIdleTimeout().AsDuration(); d != wantIdleTimeout {
		t.Errorf("idle timeout = %s, want %s", d, wantIdleTimeout)
	}
	if opts.GetExplicitHttpConfig().GetHttpProtocolOptions() == nil {
		t.Errorf("upstream protocol = %v, want explicit HTTP/1.1 (Envoy's default without options)", opts.GetUpstreamProtocolOptions())
	}
	if err := opts.Validate(); err != nil {
		t.Errorf("Envoy would reject the protocol options: %v", err)
	}
	if err := got.Validate(); err != nil {
		t.Errorf("Envoy would reject the cluster: %v", err)
	}
}

func TestAdjustCluster_SetsTheIdleTimeoutOnACPKCluster(t *testing.T) {
	c := cpkCluster()
	if err := AdjustCluster(c); err != nil {
		t.Fatalf("AdjustCluster: %v", err)
	}
	assertIdleTimeoutCluster(t, c)

	// Only the protocol options change.
	want := cpkCluster()
	c.TypedExtensionProtocolOptions = nil
	if !proto.Equal(c, want) {
		t.Errorf("AdjustCluster changed more than the protocol options:\n got %v\nwant %v", c, want)
	}
}

func TestAdjustCluster_KeepsAnExplicitProtocolAndIdleTimeout(t *testing.T) {
	h2 := &upstreamhttpv3.HttpProtocolOptions{
		UpstreamProtocolOptions: &upstreamhttpv3.HttpProtocolOptions_ExplicitHttpConfig_{
			ExplicitHttpConfig: &upstreamhttpv3.HttpProtocolOptions_ExplicitHttpConfig{
				ProtocolConfig: &upstreamhttpv3.HttpProtocolOptions_ExplicitHttpConfig_Http2ProtocolOptions{
					Http2ProtocolOptions: &corev3.Http2ProtocolOptions{},
				},
			},
		},
	}
	c := cpkCluster()
	c.TypedExtensionProtocolOptions = map[string]*anypb.Any{httpProtocolOptionsKey: mustAny(t, h2)}
	if err := AdjustCluster(c); err != nil {
		t.Fatalf("AdjustCluster: %v", err)
	}
	opts := httpOptions(t, c)
	if opts.GetExplicitHttpConfig().GetHttp2ProtocolOptions() == nil {
		t.Errorf("an HTTP/2 backend must stay HTTP/2, got %v", opts.GetUpstreamProtocolOptions())
	}
	if d := opts.GetCommonHttpProtocolOptions().GetIdleTimeout().AsDuration(); d != wantIdleTimeout {
		t.Errorf("idle timeout = %s, want %s", d, wantIdleTimeout)
	}

	// An idle timeout CPK chose itself wins.
	h2.CommonHttpProtocolOptions = &corev3.HttpProtocolOptions{IdleTimeout: durationpb.New(time.Second)}
	c.TypedExtensionProtocolOptions[httpProtocolOptionsKey] = mustAny(t, h2)
	if err := AdjustCluster(c); err != nil {
		t.Fatalf("AdjustCluster: %v", err)
	}
	if d := httpOptions(t, c).GetCommonHttpProtocolOptions().GetIdleTimeout().AsDuration(); d != time.Second {
		t.Errorf("idle timeout = %s, want the cluster's own 1s", d)
	}
}

func assertResetRetry(t *testing.T, vh *routev3.VirtualHost) {
	t.Helper()
	p := vh.GetRetryPolicy()
	if p == nil {
		t.Fatalf("virtual host %s has no retry policy", vh.GetName())
	}
	if p.GetRetryOn() != "reset" {
		t.Errorf("retry_on = %q, want %q", p.GetRetryOn(), "reset")
	}
	if n := p.GetNumRetries().GetValue(); n != wantRetries {
		t.Errorf("num_retries = %d, want %d", n, wantRetries)
	}
	var methods []string
	for _, h := range p.GetRetriableRequestHeaders() {
		if h.GetName() != ":method" {
			t.Errorf("retries gated on header %q, want :method", h.GetName())
		}
		methods = append(methods, h.GetStringMatch().GetExact())
	}
	want := wantRetriedMethods
	if len(methods) != len(want) {
		t.Fatalf("retried methods = %v, want %v", methods, want)
	}
	for i := range want {
		if methods[i] != want[i] {
			t.Fatalf("retried methods = %v, want %v", methods, want)
		}
	}
	if err := vh.Validate(); err != nil {
		t.Errorf("Envoy would reject the virtual host: %v", err)
	}
}

func TestAdjustRouteConfiguration_RetriesSafeMethodsOnReset(t *testing.T) {
	rc := cpkRouteConfiguration()
	AdjustRouteConfiguration(rc)
	assertResetRetry(t, rc.GetVirtualHosts()[0])

	// A policy already on the virtual host is left alone.
	own := &routev3.RetryPolicy{RetryOn: "5xx"}
	rc = cpkRouteConfiguration()
	rc.VirtualHosts[0].RetryPolicy = own
	AdjustRouteConfiguration(rc)
	if rc.GetVirtualHosts()[0].GetRetryPolicy() != own {
		t.Errorf("an existing retry policy was replaced")
	}
}

func TestRegister_IsIdempotent(t *testing.T) {
	Register()
	Register()
	c, ok := encoding.GetCodecV2(grpcproto.Name).(codec)
	if !ok {
		t.Fatalf("the proto codec is %T, want the gatewayproxy codec", encoding.GetCodecV2(grpcproto.Name))
	}
	if _, wrapped := c.CodecV2.(codec); wrapped {
		t.Fatal("Register wrapped the codec twice")
	}
}

func TestCodec_LeavesOtherMessagesAlone(t *testing.T) {
	Register()
	listener := &listenerv3.Listener{Name: "listener-80"}
	resp := &discoveryv3.DiscoveryResponse{
		VersionInfo: "1",
		TypeUrl:     resourcev3.ListenerType,
		Resources:   []*anypb.Any{mustAny(t, listener)},
	}
	got, err := encoding.GetCodecV2(grpcproto.Name).Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	want, err := proto.Marshal(resp)
	if err != nil {
		t.Fatalf("proto.Marshal: %v", err)
	}
	if !bytes.Equal(got.Materialize(), want) {
		t.Error("a listener response was re-encoded")
	}
}

func TestAdjustResponse_LeavesTheCachedResponseAlone(t *testing.T) {
	resp := &discoveryv3.DiscoveryResponse{
		VersionInfo: "1",
		TypeUrl:     resourcev3.ClusterType,
		Resources:   []*anypb.Any{mustAny(t, cpkCluster())},
	}
	before, ok := proto.Clone(resp).(*discoveryv3.DiscoveryResponse)
	if !ok {
		t.Fatal("clone")
	}
	out := adjustResponse(resp)
	if !proto.Equal(resp, before) {
		t.Error("adjustResponse modified its input, which go-control-plane caches")
	}
	if proto.Equal(out, before) {
		t.Error("adjustResponse returned the response unchanged")
	}
}

// TestXDSServer_SendsAdjustedResources runs go-control-plane's xDS server, as
// cloud-provider-kind does, and reads the clusters and routes over ADS, as
// the Gateway proxy does: the settings must be on the wire, whatever CPK put
// in its snapshot.
func TestXDSServer_SendsAdjustedResources(t *testing.T) {
	Register()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	const node = "gateway-proxy"
	snapshotCache := cachev3.NewSnapshotCache(false, cachev3.IDHash{}, nil)
	snapshot, err := cachev3.NewSnapshot("1", map[resourcev3.Type][]types.Resource{
		resourcev3.ClusterType: {cpkCluster()},
		resourcev3.RouteType:   {cpkRouteConfiguration()},
	})
	if err != nil {
		t.Fatalf("NewSnapshot: %v", err)
	}
	if err := snapshotCache.SetSnapshot(ctx, node, snapshot); err != nil {
		t.Fatalf("SetSnapshot: %v", err)
	}

	server := grpc.NewServer()
	discoveryv3.RegisterAggregatedDiscoveryServiceServer(server, serverv3.NewServer(ctx, snapshotCache, serverv3.CallbackFuncs{}))
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	go func() { _ = server.Serve(lis) }()
	defer server.Stop()

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = conn.Close() }()
	stream, err := discoveryv3.NewAggregatedDiscoveryServiceClient(conn).StreamAggregatedResources(ctx)
	if err != nil {
		t.Fatalf("opening ADS stream: %v", err)
	}

	fetch := func(typeURL string, names ...string) *anypb.Any {
		t.Helper()
		if err := stream.Send(&discoveryv3.DiscoveryRequest{
			Node:          &corev3.Node{Id: node},
			TypeUrl:       typeURL,
			ResourceNames: names,
		}); err != nil {
			t.Fatalf("requesting %s: %v", typeURL, err)
		}
		resp, err := stream.Recv()
		if err != nil {
			t.Fatalf("receiving %s: %v", typeURL, err)
		}
		if resp.GetTypeUrl() != typeURL || len(resp.GetResources()) != 1 {
			t.Fatalf("got %d resources of %s, want 1 %s", len(resp.GetResources()), resp.GetTypeUrl(), typeURL)
		}
		return resp.GetResources()[0]
	}

	cluster := &clusterv3.Cluster{}
	if err := fetch(resourcev3.ClusterType).UnmarshalTo(cluster); err != nil {
		t.Fatalf("decoding cluster: %v", err)
	}
	assertIdleTimeoutCluster(t, cluster)

	rc := &routev3.RouteConfiguration{}
	if err := fetch(resourcev3.RouteType, "route-80").UnmarshalTo(rc); err != nil {
		t.Fatalf("decoding route configuration: %v", err)
	}
	assertResetRetry(t, rc.GetVirtualHosts()[0])
}

func mustAny(t *testing.T, m proto.Message) *anypb.Any {
	t.Helper()
	a, err := anypb.New(m)
	if err != nil {
		t.Fatalf("anypb.New: %v", err)
	}
	return a
}
