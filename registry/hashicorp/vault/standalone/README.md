---
title: "Vault"
description: "Single-node HashiCorp Vault in dev mode"
tags: [security]
---

# Vault

Deploys a single-node HashiCorp Vault server in dev mode (pre-unsealed,
in-memory backend) with host access on port 30820.

## Install gck

```bash
go install github.com/gravitee-io-labs/gck@latest
```

For other installation methods, see [Installation](https://gravitee-io-labs.github.io/gck/docs/getting-started/installation/).

## Usage

### Create

```bash
gck create --from hashicorp/vault/standalone
```

### Cleanup

```bash
gck delete
```

## Quick Start

Configure the Vault CLI and check the server status:

```bash
export VAULT_ADDR=http://localhost:30820
export VAULT_TOKEN=root
vault status
```

Write and read a test secret:

```bash
vault kv put secret/hello foo=bar
vault kv get secret/hello
```

The Vault UI is available at [http://localhost:30820](http://localhost:30820) (token: `root`).

For a guided introduction, see the [Vault Getting Started tutorials](https://developer.hashicorp.com/vault/tutorials/getting-started).

## Read 1Password secrets

`--enable-onepassword` adds a [1Password Connect](https://developer.1password.com/docs/connect/)
server to the cluster and mounts the
[1Password secrets engine](https://github.com/1Password/vault-plugin-secrets-onepassword)
at `op/`, so Vault reads the items of your 1Password vaults.

Connect is tied to your 1Password account, so first create a Connect server
with access to the vaults you need, then an access token for it
(see [Get started with a 1Password Connect server](https://developer.1password.com/docs/connect/get-started/)).
Save the server's `1password-credentials.json` to
`~/opt/1password/1password-credentials.json` (or pass
`--set credentialsFile=/path/to/1password-credentials.json`) and export the
token:

```bash
export OP_CONNECT_TOKEN=<your access token>
gck create --from hashicorp/vault/standalone --enable-onepassword
```

> `gck create` stops before creating the cluster when the credentials file or
> `OP_CONNECT_TOKEN` is missing.

List the vaults the token can read, then read an item:

```bash
vault list op/vaults
vault list op/vaults/<vault-name-or-uuid>/items
vault read op/vaults/<vault-name-or-uuid>/items/<item-title-or-uuid>
```

The Connect API is also reachable from your host at
[http://localhost:30808](http://localhost:30808) with the same token.

| Parameter  | Value           |
|------------|-----------------|
| Root token | root            |
| Mode       | dev (in-memory) |
