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

## Install gck

```bash
go install github.com/gravitee-io-labs/gck@latest
```

For other installation methods, see [Installation](https://gravitee-io-labs.github.io/gck/docs/getting-started/installation/).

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
gck create --from modelcontextprotocol/inspector/standalone --from ibm/fast-time-server
```

Then add `http://fast-time-server:8080` with the `streamable-http`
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
