# terraform-provider-ugreen

An unofficial Terraform provider for **UGREEN NAS** devices running **UGOS
Pro**, built on the [`ugreen-go`](https://github.com/lareira/ugreen-go) SDK.

UGOS Pro ships a web UI but no public API documentation, so the API is
reverse-engineered from that UI. It is unsupported by UGREEN and firmware
updates can change it: keep direct web UI access available before you apply
changes to storage, networking, or access control.

```hcl
terraform {
  required_providers {
    ugreen = {
      source = "lareira/ugreen"
    }
  }
}

provider "ugreen" {
  host                 = "192.0.2.20" # or UGREEN_HOST
  username             = "admin"     # or UGREEN_USER
  password             = var.nas_password
  insecure_skip_verify = true
}
```

## What it covers

Shipping today:

- `ugreen` provider configuration: host, credentials, TLS pinning, and the `UGREEN_*` environment fallbacks
- `ugreen_user` resource: local account CRUD, import by uid, read-modify-write updates, sealed-password delete
- `ugreen_users` data source: the Control Panel's account listing

Groups, shared folders and their ACLs, storage data sources, and iSCSI are
next: the [epic in #1](https://github.com/lareira/terraform-provider-ugreen/issues/1)
tracks each slice as a sub-issue, with its acceptance criteria and the SDK
surface it consumes. Every slice lands only once `ugreen-go` models the
operation, so the provider never talks to the API directly.

## Requirements

- Terraform 1.5 or newer
- A UGOS Pro NAS reachable from the Terraform host
- An administrator account (most operations require one)

## Using the provider

Once published, `terraform init` resolves it from the Registry. Until then,
build it locally and point Terraform at the binary with a
[development override](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers):

```sh
go build -o ~/.terraform.d/plugins/registry.terraform.io/lareira/ugreen/0.1.0/linux_amd64/terraform-provider-ugreen_v0.1.0 .
```

## Credentials and TLS

Every provider attribute falls back to the environment variable the `ugreen`
CLI and `ugreen-mcp` use, so one set of variables drives all three:

| Attribute | Environment | Notes |
| --- | --- | --- |
| `host` | `UGREEN_HOST` | `192.0.2.20` or `https://nas.local:9443` |
| `username` | `UGREEN_USER` (or `UGREEN_USERNAME`) | |
| `password` | `UGREEN_PASSWORD` | sealed per request by the SDK |
| `insecure_skip_verify` | `UGREEN_INSECURE` | `1`, `true`, or `yes` |
| `certificate_fingerprint` | `UGREEN_CERT_FINGERPRINT` | SHA-256 of the leaf certificate, colons optional; wins over skipping verification |

`certificate_fingerprint` is the safe option for a self-signed NAS
certificate: a mismatch fails the connection instead of falling back.

## Development

```sh
go build ./...
go vet ./...
go test ./...
```

Unit tests cover the schema and the request/state mapping against the SDK.
Live tests are opt-in (they touch a real NAS):

```sh
TF_ACC=1 UGREEN_HOST=... UGREEN_USER=... UGREEN_PASSWORD=... go test ./internal/provider -run TestAcc
```

## Releasing

Tags are `vX.Y.Z`. The `Release` workflow builds the provider for the
platforms the Terraform Registry expects, signs the checksums with the GPG
key in the `GPG_PRIVATE_KEY`/`PASSPHRASE` repository secrets, and publishes
the GitHub release. Register the matching public key at
[registry.terraform.io/settings/gpg-keys](https://registry.terraform.io/settings/gpg-keys)
before the first release, then publish the provider from the Registry's
*Publish > Provider* page.

## License

[PolyForm Noncommercial 1.0.0](LICENSE) with attribution via [NOTICE](NOTICE).
