---
title: "MCP Inspector"
description: "Web UI for testing and debugging MCP servers, with a test server ready to connect"
tags: [ai]
---

# MCP Inspector

Deploys the official [MCP Inspector](https://github.com/modelcontextprotocol/inspector)
into a local Kind cluster, next to the FastMCP test server. The inspector
runs inside the cluster, so it reaches MCP servers by their Kubernetes
service names, including servers that have no host port.

- UI: `http://localhost:30274`. No account or sign-in.
- Server list: starts with `fastmcp` (`http://fastmcp:8000/mcp`), a
  deterministic server with tools, resources, and prompts. It is also
  reachable from the host at `http://localhost:30800/mcp`.

To inspect the MCP servers of another stack, compose
`modelcontextprotocol/inspector/base` onto it instead -- see
[Composing with another stack](#composing-with-another-stack) below.

## Install gck

```bash
go install github.com/gravitee-io-labs/gck@latest
```

For other installation methods, see [Installation](https://gravitee-io-labs.github.io/gck/docs/getting-started/installation/).

The inspector is reachable on `http://localhost:30274` with no extra setup. To
serve it on a hostname, pass `--enable-route` (see
[Serving the inspector on a hostname](#serving-the-inspector-on-a-hostname));
that turns on local DNS, which needs a one-time OS setup (may require `sudo`):

```bash
gck setup dns
```

See the [Networking guide](https://gravitee-io-labs.github.io/gck/docs/guides/networking/#local-dns) for details.

## Usage

### Create

```bash
gck create --from modelcontextprotocol/inspector/standalone
```

### Cleanup

```bash
gck delete
```

## Quick Start

Open the inspector:

```bash
open http://localhost:30274
```

`fastmcp` is listed but not connected: flip its toggle, then open the
**Tools** tab to list and call its tools. **Prompts** and **Resources**
work the same way.

To inspect another server in the cluster, add it from the UI by its
in-cluster URL, for example `http://<service>.<namespace>:<port>/mcp`.
Compose its context to bring it into the same cluster:

```bash
gck create --from ibm/fast-time-server --from modelcontextprotocol/inspector/standalone
```

The last context in `--from` names the cluster, so this one is called
`mcp-inspector`. Then add `http://fast-time-server:8080` with the `streamable-http`
transport. The inspector connects to one server at a time: disconnect
`fastmcp` before you connect the new one. Servers you add stay listed
across restarts of the inspector, until the pod is recreated.

To start with a different server list, pass it as `mcp.json` content:

```bash
gck create --from modelcontextprotocol/inspector/standalone \
  --set catalog='{"mcpServers":{"time":{"type":"streamable-http","url":"http://fast-time-server:8080"}}}'
```

Scripts can call the inspector's API with the
`x-mcp-remote-auth: Bearer gck-local-mcp-inspector-api-token` header; set
your own token, at least 32 characters, with `--set apiToken=...`.

> The inspector can start processes inside its pod (stdio servers), and its
> page hands its API token to anyone who loads it. Its port listens on every
> network interface of your machine, so do not run this context on a network
> you do not trust.

## Serving the inspector on a hostname

Pass `--enable-route` to serve the inspector through the Kubernetes Gateway
API with a local DNS record:

```bash
gck create --from modelcontextprotocol/inspector/standalone --enable-route
```

The inspector is then available at `http://mcp-inspector.gck.local`, alongside
the NodePort, and the Apps tab loads its sandbox from
`http://mcp-inspector-sandbox.gck.local`, which must stay a different origin.
Override them with `--set hostname=...` and `--set sandboxHostname=...`.

The flag turns on gck's `gateway` and `dns` features, which brings up a
cloud-provider-kind load balancer and the local DNS server. On macOS the load
balancer needs a packet tunnel, so `gck create` prompts for your password.

## Composing with another stack

`modelcontextprotocol/inspector/base` is the inspector without a cluster of its
own and without `fastmcp`, with an empty server list. Compose it onto the stack
whose MCP servers you want to inspect, so the inspector runs in the same
cluster:

```bash
gck create --from gravitee-io/apim --from modelcontextprotocol/inspector/base --enable-route
```

The product context keeps naming the cluster. From the inspector, add a server
by its Service name, or by the `*.gck.local` hostname the stack serves it on:
gck makes those resolve inside the cluster as well as on your machine.

To add the inspector to a cluster that is already running, name its
components in a patch file:

```yaml
# inspector-patch.yaml
components:
  - name: mcp-inspector
  - name: mcp-inspector-route
```

Then patch with the cluster's contexts and the base in `--from`, and collect
the new hostnames:

```bash
gck patch inspector-patch.yaml --name gravitee \
  --from gravitee-io/apim --from modelcontextprotocol/inspector/base --enable-route
gck refresh dns
```

A running Kind cluster cannot gain host ports, so reach the inspector at
`http://mcp-inspector.gck.local` rather than `localhost:30274`.
