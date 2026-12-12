// Package gatewayproxy adjusts the Envoy configuration that cloud-provider-kind
// (CPK) programs into Gateway proxies, for settings CPK does not expose.
//
// CPK builds every backend cluster with nothing but a connect timeout, so Envoy
// keeps idle upstream connections for its default of one hour. Backends close
// theirs much sooner (nginx after 65 s, Jetty after 30 s, Node.js and uvicorn
// after 5 s). When Envoy reuses a connection at the moment the backend closes
// it, the request fails with a 503 "upstream connect error or disconnect/reset
// before headers. reset reason: connection termination" that the backend never
// logged.
//
// CPK runs in-process (gck cpk serve) and sends its configuration to the
// proxies over xDS, through gRPC's registered "proto" codec. Register wraps
// that codec so that every Cluster and RouteConfiguration leaving the process
// carries the settings below. Every other message passes through unchanged,
// and the controller's xDS server is the only gRPC server in that process.
//
// This stands in for a fix in CPK itself: once CPK sets an upstream idle
// timeout on the clusters it builds, AdjustCluster leaves them alone and this
// package can go.
package gatewayproxy

import (
	"time"

	clusterv3 "github.com/envoyproxy/go-control-plane/envoy/config/cluster/v3"
	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	upstreamhttpv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/upstreams/http/v3"
	discoveryv3 "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	matcherv3 "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"
	resourcev3 "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"google.golang.org/grpc/encoding"
	grpcproto "google.golang.org/grpc/encoding/proto"
	"google.golang.org/grpc/mem"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/wrapperspb"
	"k8s.io/klog/v2"
)

// UpstreamIdleTimeout is how long a Gateway proxy keeps an idle connection to
// a backend before closing it.
//
// It must stay below the keep-alive timeout of every backend, so that the
// proxy, not the backend, closes an idle connection and never sends a request
// on one the backend is closing. 4 s is under the 5 s that Node.js, uvicorn
// and Apache httpd default to, the shortest in common use. Reconnecting after
// 4 s of silence costs one in-cluster TCP handshake.
const UpstreamIdleTimeout = 4 * time.Second

// RetriedMethods are the methods a Gateway proxy retries when the backend
// resets the connection before answering. They are the HTTP methods defined as
// safe (RFC 9110, section 9.2.1): sending one twice cannot change server state.
// PUT and DELETE are idempotent but not safe, and a retried DELETE that had in
// fact succeeded answers 404, so they are left out.
var RetriedMethods = []string{"GET", "HEAD", "OPTIONS"}

// RetryAttempts is how many times a Gateway proxy retries one of
// RetriedMethods after a reset.
const RetryAttempts = 2

const httpProtocolOptionsKey = "envoy.extensions.upstreams.http.v3.HttpProtocolOptions"

// Register makes every Gateway proxy configuration this process sends over
// xDS carry UpstreamIdleTimeout on its clusters and the reset retry on its
// virtual hosts. Calling it more than once has no further effect.
//
// gRPC's codec registry is not synchronized: call Register before anything in
// the process starts a gRPC server or client.
func Register() {
	current := encoding.GetCodecV2(grpcproto.Name)
	if _, done := current.(codec); done {
		return
	}
	encoding.RegisterCodecV2(codec{CodecV2: current})
}

// codec is gRPC's proto codec, with xDS discovery responses adjusted before
// they are encoded.
type codec struct {
	encoding.CodecV2
}

func (c codec) Marshal(v any) (mem.BufferSlice, error) {
	switch msg := v.(type) {
	case *discoveryv3.DiscoveryResponse:
		v = adjustResponse(msg)
	case *discoveryv3.DeltaDiscoveryResponse:
		v = adjustDeltaResponse(msg)
	}
	return c.CodecV2.Marshal(v)
}

// adjustResponse returns resp with its clusters or route configurations
// adjusted. resp is left untouched: go-control-plane caches it and sends the
// same value to every proxy that asks.
//
// A resource that cannot be adjusted is a resource the proxy would reject
// anyway, so the response is then sent as CPK built it.
func adjustResponse(resp *discoveryv3.DiscoveryResponse) *discoveryv3.DiscoveryResponse {
	adjust := adjusterFor(resp.GetTypeUrl())
	if adjust == nil {
		return resp
	}
	out, ok := proto.Clone(resp).(*discoveryv3.DiscoveryResponse)
	if !ok {
		return resp
	}
	for _, res := range out.GetResources() {
		if err := adjust(res); err != nil {
			klog.Warningf("gateway proxy: sending %s as built, could not adjust it: %v", resp.GetTypeUrl(), err)
			return resp
		}
	}
	return out
}

// adjustDeltaResponse is adjustResponse for the incremental xDS protocol.
func adjustDeltaResponse(resp *discoveryv3.DeltaDiscoveryResponse) *discoveryv3.DeltaDiscoveryResponse {
	adjust := adjusterFor(resp.GetTypeUrl())
	if adjust == nil {
		return resp
	}
	out, ok := proto.Clone(resp).(*discoveryv3.DeltaDiscoveryResponse)
	if !ok {
		return resp
	}
	for _, res := range out.GetResources() {
		if res.GetResource() == nil {
			continue
		}
		if err := adjust(res.GetResource()); err != nil {
			klog.Warningf("gateway proxy: sending %s as built, could not adjust it: %v", resp.GetTypeUrl(), err)
			return resp
		}
	}
	return out
}

func adjusterFor(typeURL string) func(*anypb.Any) error {
	switch typeURL {
	case resourcev3.ClusterType:
		return rewrite(func() *clusterv3.Cluster { return &clusterv3.Cluster{} }, AdjustCluster)
	case resourcev3.RouteType:
		return rewrite(func() *routev3.RouteConfiguration { return &routev3.RouteConfiguration{} },
			func(rc *routev3.RouteConfiguration) error {
				AdjustRouteConfiguration(rc)
				return nil
			})
	}
	return nil
}

// rewrite decodes an Any into a new message, applies fn and encodes the result
// back in place, deterministically as go-control-plane does.
func rewrite[T proto.Message](newMsg func() T, fn func(T) error) func(*anypb.Any) error {
	return func(a *anypb.Any) error {
		msg := newMsg()
		if err := a.UnmarshalTo(msg); err != nil {
			return err
		}
		if err := fn(msg); err != nil {
			return err
		}
		return anypb.MarshalFrom(a, msg, proto.MarshalOptions{Deterministic: true})
	}
}

// AdjustCluster sets UpstreamIdleTimeout on c, unless c already sets an idle
// timeout of its own. A cluster with no HTTP protocol options is given an
// explicit HTTP/1.1 configuration, which is what the proxy uses without one:
// Envoy rejects protocol options that do not name the upstream protocol.
func AdjustCluster(c *clusterv3.Cluster) error {
	opts := &upstreamhttpv3.HttpProtocolOptions{}
	if existing, ok := c.GetTypedExtensionProtocolOptions()[httpProtocolOptionsKey]; ok {
		if err := existing.UnmarshalTo(opts); err != nil {
			return err
		}
	}
	if opts.GetCommonHttpProtocolOptions().GetIdleTimeout() != nil {
		return nil
	}
	if opts.CommonHttpProtocolOptions == nil {
		opts.CommonHttpProtocolOptions = &corev3.HttpProtocolOptions{}
	}
	opts.CommonHttpProtocolOptions.IdleTimeout = durationpb.New(UpstreamIdleTimeout)
	if opts.UpstreamProtocolOptions == nil {
		opts.UpstreamProtocolOptions = &upstreamhttpv3.HttpProtocolOptions_ExplicitHttpConfig_{
			ExplicitHttpConfig: &upstreamhttpv3.HttpProtocolOptions_ExplicitHttpConfig{
				ProtocolConfig: &upstreamhttpv3.HttpProtocolOptions_ExplicitHttpConfig_HttpProtocolOptions{
					HttpProtocolOptions: &corev3.Http1ProtocolOptions{},
				},
			},
		}
	}

	packed, err := anypb.New(opts)
	if err != nil {
		return err
	}
	if c.TypedExtensionProtocolOptions == nil {
		c.TypedExtensionProtocolOptions = map[string]*anypb.Any{}
	}
	c.TypedExtensionProtocolOptions[httpProtocolOptionsKey] = packed
	return nil
}

// AdjustRouteConfiguration gives every virtual host of rc that has no retry
// policy one that retries RetriedMethods when the backend resets the
// connection before sending response headers. A retry policy set on a route
// still takes precedence over the virtual host's.
func AdjustRouteConfiguration(rc *routev3.RouteConfiguration) {
	for _, vh := range rc.GetVirtualHosts() {
		if vh.GetRetryPolicy() == nil {
			vh.RetryPolicy = resetRetryPolicy()
		}
	}
}

func resetRetryPolicy() *routev3.RetryPolicy {
	methods := make([]*routev3.HeaderMatcher, 0, len(RetriedMethods))
	for _, m := range RetriedMethods {
		methods = append(methods, &routev3.HeaderMatcher{
			Name: ":method",
			HeaderMatchSpecifier: &routev3.HeaderMatcher_StringMatch{
				StringMatch: &matcherv3.StringMatcher{
					MatchPattern: &matcherv3.StringMatcher_Exact{Exact: m},
				},
			},
		})
	}
	return &routev3.RetryPolicy{
		// "reset" covers a connection the backend closes or resets before
		// any response header, including one it refuses outright.
		RetryOn:                 "reset",
		NumRetries:              wrapperspb.UInt32(RetryAttempts),
		RetriableRequestHeaders: methods,
	}
}
