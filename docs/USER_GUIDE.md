# Multi-Cloud Terraform Provider (`terraform-provider-multicloud`) User Guide (`v0.2.0`)

Welcome to the user guide and operations runbook for `terraform-provider-multicloud` **`v0.2.0`**. This guide walks platform engineering and DevOps teams through provider setup, authentication, HCL resource declarations, `extra_config` escape hatches, pre-apply security/FinOps/GreenOps intelligence, data sources, legacy Terraform migration, and the included CLI tooling suite.

> For internal system design, transport/SSRF hardening, and concurrency details, see [docs/ARCHITECTURE.md](ARCHITECTURE.md). For the full 96-resource mapping matrix and schemas, see [docs/RESOURCES_REFERENCE.md](RESOURCES_REFERENCE.md).

---

## 1. Provider Version & Authentication Setup

Pin the `v0.2.0` release in your Terraform configuration:

```hcl
terraform {
  required_providers {
    multicloud = {
      source  = "abmarcum/multicloud"
      version = "~> 0.2.0"
    }
  }
}
```

### 1.1 AWS Authentication (Ambient IRSA / Static Credentials / Env Vars)
The provider supports ambient short-lived IAM credentials (recommended for EKS / EC2), environment variables (`AWS_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_ACCOUNT_ID`), named profiles (`~/.aws/credentials`), or explicit HCL attributes:

```hcl
provider "multicloud" {
  aws {
    region     = "us-west-2"
    access_key = var.aws_access_key # Optional if using ambient credentials / AWS IRSA
    secret_key = var.aws_secret_key # Optional
  }
}
```

### 1.2 GCP Authentication (Workload Identity / Service Account ADC)
Supports Application Default Credentials (ADC) or explicit JSON service account keys:

```hcl
provider "multicloud" {
  gcp {
    project     = "my-gcp-project-id"
    region      = "us-central1"
    credentials = file("${path.module}/service-account.json") # Optional if using ADC
  }
}
```

### 1.3 Azure Authentication (Entra ID / Client Secret)
Supports Azure Managed Service Identity (MSI) or service principal credentials:

```hcl
provider "multicloud" {
  azure {
    subscription_id = var.azure_subscription_id
    tenant_id       = var.azure_tenant_id
    client_id       = var.azure_client_id
    client_secret   = var.azure_client_secret
    resource_group  = "rg-multicloud-prod"
  }
}
```

### 1.4 Live Cloud API Execution vs Offline Mock Mode (`mock_mode`)
By default, `mock_mode` is **disabled (`false`)**. `terraform plan` and `terraform apply` execute live API calls directly against AWS SDK, GCP REST, and Azure ARM endpoints. If credentials are empty or invalid, authentic cloud diagnostics will be returned.

To enable offline simulation / CI/CD dry runs:

```hcl
provider "multicloud" {
  mock_mode = true # Enables offline synthetic provisioning
}
```

Or set the environment variable:
```bash
export MULTICLOUD_MOCK_MODE=true
```

---

## 2. Core HCL Provisioning & Cloud-Specific Pass-Through (`extra_config`)

Unified resources abstract 90%+ of standard cloud properties across AWS, GCP, and Azure. For cloud-specific escape-hatch parameters, use the optional **`extra_config` map block**:

```hcl
# AWS Storage Bucket with custom S3 Bucket Key Enabled
resource "multicloud_storage_bucket" "aws_data" {
  provider_type      = "aws"
  bucket_name        = "company-prod-storage-aws"
  region             = "us-west-2"
  versioning_enabled = true

  extra_config = {
    "aws_s3_bucket_key_enabled" = "true"
    "aws_force_destroy"         = "true"
  }
}

# GCP Storage Bucket with Custom Storage Class
resource "multicloud_storage_bucket" "gcp_data" {
  provider_type      = "gcp"
  bucket_name        = "company-prod-storage-gcp"
  region             = "us-central1"

  extra_config = {
    "gcp_storage_class" = "NEARLINE"
  }
}

# Intel Xeon Virtual Machine with Explicit Instance Type
resource "multicloud_virtual_machine" "app_server" {
  provider_type = "aws"
  vm_name       = "prod-app-server"
  region        = "us-west-2"
  size_tier     = "medium"      # Defaults to Intel Xeon Ice Lake (m6i.large)
  instance_type = "m6i.xlarge"  # Explicit Intel Xeon Platinum instance type SKU
}
```

---

## 3. Pre-Apply Security & Cost Intelligence

During `Create` and `Update` lifecycles, the provider automatically executes pre-apply security and FinOps controls:

1. **Built-In Policy Enforcement (`policy.go` & `security_auditor.go`)**: Enforces encryption-at-rest on `storage_bucket`, `block_volume`, `shared_filesystem`, and `backup_vault`; blocks public storage buckets and databases; enforces KMS key rotation; validates IPv4/IPv6 `cidr_block` notation on `virtual_network` and `subnet`; and flags CIS/SOC 2 violations.
2. **Pre-Apply Monthly Cost Estimator (`cost_estimator.go`)**: Queries live public pricing APIs (Azure Retail REST API with OData SKU validation, AWS `AWS_PRICING_OFFER_URL` with SSRF URL validation, GCP `GCP_BILLING_API_KEY` sent via `X-Goog-Api-Key` header) with bounded TTL caching and offline fallback resiliency across all 96 resources.
3. **Cost Optimization Advisor (`cost_optimizer.go`)**: Suggests Arm64-based AWS Graviton (`t4g.*`), GCP Tau ARM (`t2a-standard-*`), and Azure Ampere Altra (`Standard_D*ps_v5`) instances for ~20% monthly cost savings.
4. **Recursive Secret Leak Scanner (`secret_scanner.go`)**: Blocks hardcoded AWS access/secret keys (`=` and JSON/YAML `:`), RSA/EC/DSA/OpenSSH/PKCS#8 private keys, GCP service account JSONs & API keys, Azure Storage `AccountKey`s, JWTs, GitHub PATs, and Slack tokens recursively across top-level attributes, inline code/policies (`user_data`, `code_content`, `config_value`, `definition`, `assume_role_policy`, `policy_json`, `schema_definition`), and nested maps/slices (`environment_variables`, `tags`, `extra_config`).
5. **Custom OPA Rego Policies (`opa_engine.go`)**: Set `export OPA_POLICY_PATH=/path/to/policies.rego` to evaluate custom `deny[msg]` and `violation[msg]` rules pre-apply. Provider credentials and internal keys are automatically stripped from the OPA input document, and policy files must be regular files `<= 1 MiB`.
6. **Reserved `extra_config` Guard**: Untrusted `extra_config` entries cannot override provider credentials (`aws_*`, `gcp_credentials`, `azure_*`), `mock_mode`, `provider_default_region`, or `_client_manager`.
7. **OpenTelemetry Exporter (`telemetry.go`)**: Set `export OTEL_EXPORTER_OTLP_ENDPOINT=https://otel-collector:4318/v1/logs` to stream structured provision/read/update/delete events over an SSRF-protected, TLS 1.2+ pooled HTTP client.

---

## 4. Data Sources (10 Unified Data Sources)

Query existing cloud resources, logical region mappings, native SKUs, compliance audits, secrets, IP ranges, AZs, and FinOps/GreenOps estimates directly in HCL:

```hcl
data "multicloud_region_map" "primary" {
  logical_region = "us-east"
}

data "multicloud_instance_types" "arm_workers" {
  provider_type = "aws"
  min_vcpus     = 4
  min_memory_gb = 16
  architecture  = "arm64"
}

data "multicloud_compliance_audit" "bucket_check" {
  provider_type      = "aws"
  resource_type      = "storage_bucket"
  resource_name      = "company-shared-assets"
  is_public          = false
  encryption_enabled = true
}

data "multicloud_carbon_estimate" "vm_carbon" {
  provider_type = "gcp"
  region        = "us-central1"
  resource_type = "virtual_machine"
  size_tier     = "large"
}

data "multicloud_resource" "shared_bucket" {
  provider_type = "aws"
  resource_type = "storage_bucket"
  name          = "company-shared-assets"
  region        = "us-west-2"
}

data "multicloud_cost_estimate" "vm_estimate" {
  provider_type = "gcp"
  resource_type = "virtual_machine"
  size_tier     = "large"
}
```

See [docs/data-sources/](data-sources/) for full reference schemas for all 10 data sources (`multicloud_resource`, `multicloud_cost_estimate`, `multicloud_region_map`, `multicloud_instance_types`, `multicloud_compliance_audit`, `multicloud_kms_compliance`, `multicloud_secret_value`, `multicloud_ip_ranges`, `multicloud_availability_zones`, `multicloud_carbon_estimate`).

---

## 5. Migrating Existing AWS, GCP, and Azure Infrastructure (`tf-migrate`)

Use the included **`tf-migrate` CLI tool** to convert existing legacy AWS (`aws_*`), GCP (`google_*`), and Azure (`azurerm_*`) `.tf` files into unified `multicloud_*` definitions. `tf-migrate` automatically extracts provider-specific properties into `extra_config` blocks and generates `.tfstate` migration scripts:

```bash
# Convert existing .tf files in ./legacy_tf and generate state migration script
go run ./tools/cmd/tf-migrate --input-dir ./legacy_tf --out-file multicloud_migrated.tf --migrate-state

# Preview converted HCL without modifying files
go run ./tools/cmd/tf-migrate --input-dir ./legacy_tf --dry-run
```

### Generated Migrated HCL Example:
```hcl
# Auto-generated by tf-migrate
resource "multicloud_storage_bucket" "prod_storage" {
  provider_type      = "aws"
  bucket_name        = "my-aws-bucket"
  versioning_enabled = true

  extra_config = {
    "aws_force_destroy" = "true"
  }
}
```

---

## 6. Developer & Operations CLI Tooling

| Command | Purpose |
| :--- | :--- |
| `go run ./tools/cmd/drift-detector --state terraform.tfstate` | Compares `.tfstate` against remote cloud state and CIS security rules to flag drift |
| `go run ./tools/cmd/tui` | Interactive terminal inspector for monthly costs, CIS findings, and Arm64 optimizations |
| `go run ./tools/cmd/tf-migrate --input-dir ./legacy_tf --migrate-state` | Converts legacy AWS/GCP/Azure `.tf` manifests to `multicloud_*` and generates `terraform state mv` scripts |
| `go run ./tools/cmd/gen-resources` | Validates metadata and mandatory schema attributes across all 96 unified resources |
| `go run ./tools/cmd/gen-docs` | Regenerates all 96 Terraform Registry markdown pages under `docs/resources/` |
| `go run ./tools/cmd/gen-jsonschema` | Exports Draft-07 JSON Schema (`multicloud_schema.json`) covering all 96 resources |
| `go run ./tools/cmd/gen-kratix` | Exports Kratix Promise / IDP catalog manifests for all 96 unified resources |
| `go run ./tools/cmd/gen-sbom` | Exports an SPDX 2.3 SBOM (`sbom.spdx.json`) for supply-chain compliance |
| `go run ./tools/cmd/gen-coverage` | Compiles statement coverage summaries and verifies quality gate metrics |
