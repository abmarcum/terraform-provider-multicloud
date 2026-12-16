---
# subcategory: "Data Sources"
page_title: "multicloud_secret_value Data Source - terraform-provider-multicloud"
description: |-
  Reads a secret version from AWS Secrets Manager, GCP Secret Manager, or Azure Key Vault with Terraform sensitive state protection.
---

# multicloud_secret_value (Data Source)

Fetches a secret payload across AWS Secrets Manager, GCP Secret Manager, and Azure Key Vault. The returned `secret_value` attribute is marked `Sensitive: true`.

## Example Usage

```hcl
data "multicloud_secret_value" "db_password" {
  provider_type = "aws"
  secret_name   = "prod/orders/db_password"
  region        = "us-west-2"
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider (`'aws'`, `'gcp'`, or `'azure'`).
- `secret_name` (String) Secret name or identifier.

### Optional
- `region` (String) Target cloud region.
- `version_id` (String) Secret version identifier (defaults to `'latest'`).

### Read-Only
- `id` (String) Cloud-native secret identifier.
- `secret_value` (String, Sensitive) Retrieved secret value.
- `status` (String) Lifecycle status of the secret.
