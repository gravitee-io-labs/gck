---
title: "1Password Connect"
description: "1Password Connect server serving the items of your 1Password vaults over a REST API"
tags: [security]
---

# 1Password Connect

Deploys a [1Password Connect](https://developer.1password.com/docs/connect/)
server that caches the items of your 1Password vaults inside the cluster and
serves them over the Connect REST API, with host access on port 30808.

Tools and applications in the cluster reach it at
`http://onepassword-connect:8080`.

## Prerequisites

A Connect server is tied to a 1Password account, so you need one before
creating the cluster:

1. In 1Password, create a Connect server with access to the vaults you want
   to expose (Developer > Directory > Connect server, or
   `op connect server create`).
2. Save the `1password-credentials.json` file it gives you to
   `~/opt/1password/1password-credentials.json`, or pass another path with
   `--set credentialsFile=/path/to/1password-credentials.json`.
3. Create an access token for the server and keep it: clients send it to
   authenticate (`op connect token create`).

See [Get started with a 1Password Connect server](https://developer.1password.com/docs/connect/get-started/)
for the details of each step.

> `gck create` stops before creating the cluster when the credentials file is
> missing.

## Install gck

```bash
go install github.com/gravitee-io-labs/gck@latest
```

For other installation methods, see [Installation](https://gravitee-io-labs.github.io/gck/docs/getting-started/installation/).

## Usage

### Create

```bash
gck create --from 1password/connect/standalone
```

### Cleanup

```bash
gck delete
```

## Quick Start

List the vaults the access token can read:

```bash
export OP_CONNECT_HOST=http://localhost:30808
export OP_CONNECT_TOKEN=<your access token>
curl -H "Authorization: Bearer $OP_CONNECT_TOKEN" $OP_CONNECT_HOST/v1/vaults
```

Then list the items of one of them:

```bash
curl -H "Authorization: Bearer $OP_CONNECT_TOKEN" $OP_CONNECT_HOST/v1/vaults/<vault-uuid>/items
```

The 1Password CLI and SDKs use the same `OP_CONNECT_HOST` and
`OP_CONNECT_TOKEN` variables. See the
[Connect API reference](https://developer.1password.com/docs/connect/connect-api-reference/)
for every endpoint.
