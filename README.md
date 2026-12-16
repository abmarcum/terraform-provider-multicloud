# Multi-Cloud Terraform Provider (`terraform-provider-multicloud`)

[![Release](https://img.shields.io/badge/Release-v0.2.0-blue.svg)](https://github.com/abmarcum/terraform-provider-multicloud/releases/tag/v0.2.0)
[![Terraform Provider](https://img.shields.io/badge/Terraform-Plugin%20Framework-purple.svg)](https://developer.hashicorp.com/terraform/plugin/framework)
[![Go Version](https://img.shields.io/badge/Go-1.26.12+-00ADD8.svg)](https://golang.org)
[![Cloud Support](https://img.shields.io/badge/Clouds-AWS%20%7C%20GCP%20%7C%20Azure-orange.svg)](docs/RESOURCES_REFERENCE.md)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

Provision, secure, and govern **AWS**, **GCP**, and **Azure** infrastructure through a **single unified Terraform HCL schema** (`provider_type = "aws" | "gcp" | "azure"`).

`terraform-provider-multicloud` (`v0.2.0`) wraps cloud-specific APIs behind **96 unified resources** (`multicloud_*`) and **10 unified data sources** with built-in pre-apply security policies, recursive secret scanning, OPA Rego evaluation, FinOps/GreenOps estimation, and hardened HTTP transport.

---

## Documentation

| Guide | What You'll Find |
| :--- | :--- |
| **[User Guide & Operations Runbook](docs/USER_GUIDE.md)** | AWS/GCP/Azure authentication, live vs. `mock_mode`, `extra_config` escape hatches, pre-apply security/FinOps/GreenOps controls, data sources, and CLI tools (`tf-migrate`, `drift-detector`, `tui`) |
| **[Unified Resource & Data Source Reference](docs/RESOURCES_REFERENCE.md)** | Complete **96-resource** AWS/GCP/Azure mapping matrix, attribute reference, and **10 data sources** overview |
| **[Architecture & Security Hardening](docs/ARCHITECTURE.md)** | System diagram, `internal/cloud/*` subpackages, SSRF/redirect defense, OPA isolation, bounded caches, concurrency design, and CI/CD pipelines |
| **[Terraform Registry Resource Docs](docs/resources/)** | Per-resource markdown documentation with basic & advanced HCL examples for all 96 `multicloud_*` resources |
| **[Terraform Registry Data Source Docs](docs/data-sources/)** | Per-data-source schemas and examples for all 10 `multicloud_*` data sources |
| **[Contributing Guide](CONTRIBUTING.md)** | Local Go 1.26.12+ setup, race/fuzz/benchmark testing, `gosec`/`govulncheck`, and PR standards |

---

## Key Capabilities (`v0.2.0`)

- **96 Unified Resources**: Storage & lifecycle, compute, Kubernetes clusters & node pools, GPU/Spot fleets, networking & hybrid interconnects, SQL/NoSQL/Graph/Time-series databases, IAM & org governance, backup & DR failover, DNS, messaging, observability, security, and AI/ML guardrails.
- **10 Unified Data Sources**: Resource & sensitive secret lookups, logical region mapping, AZ & IP range discovery, compute SKU matching, CIS/OPA compliance & KMS rotation audits, and FinOps cost + GreenOps carbon estimates.
- **Pre-Apply Security & Compliance**: Built-in encryption/public-access/KMS/CIDR policies, recursive secret leak scanning across nested maps/slices and inline code/policies (`Create` & `Update`), and credential-isolated OPA Rego enforcement (`OPA_POLICY_PATH`).
- **Hardened Transport & Performance**: Shared TLS 1.2+ HTTP client with `netip` SSRF blocking, redirect & cross-host header guards, keep-alive body draining, cached cloud clients, bounded TTL caches, and lock-free retry backoff.
- **Live API Execution + Opt-In Mocking**: Executes live AWS, GCP, and Azure API calls by default (`mock_mode = false`), with opt-in `mock_mode = true` (`MULTICLOUD_MOCK_MODE=true`) for offline CI/CD dry runs.
- **Operations & Migration CLI Suite**: `tf-migrate`, `drift-detector`, `tui`, `gen-docs`, `gen-resources`, `gen-jsonschema`, `gen-kratix`, `gen-sbom`, and `gen-coverage`.

---

## Quick Start

```hcl
terraform {
  required_providers {
    multicloud = {
      source  = "abmarcum/multicloud"
      version = "~> 0.2.0"
    }
  }
}

provider "multicloud" {
  mock_mode = false # Set true for offline dry-run simulation

  aws { region = "us-west-2" }
  gcp { project = "my-gcp-project", region = "us-central1" }
  azure { subscription_id = var.azure_subscription_id, resource_group = "rg-multicloud" }

  default_tags = {
    environment = "production"
    managed_by  = "terraform"
  }
}

data "multicloud_region_map" "primary" {
  logical_region = "us-west"
}

resource "multicloud_storage_bucket" "data" {
  provider_type       = "aws"
  bucket_name         = "my-prod-data-bucket"
  region              = data.multicloud_region_map.primary.aws_region
  versioning_enabled  = true
  encryption_enabled  = true
  public_access_block = true
}

resource "multicloud_virtual_machine" "app" {
  provider_type = "gcp"
  vm_name       = "prod-app-server"
  region        = data.multicloud_region_map.primary.gcp_region
  size_tier     = "medium"
}
```

See [examples/main.tf](examples/main.tf) and the [User Guide](docs/USER_GUIDE.md) for full multi-cloud authentication, `extra_config` escape hatches, and migration workflows.

---

## Build & Verify

```bash
go build -o terraform-provider-multicloud .
TF_ACC=1 go test -race -count=1 ./...
go vet ./...
go run github.com/securego/gosec/v2/cmd/gosec@latest ./...
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

---

## License

Licensed under the [MIT License](LICENSE).
