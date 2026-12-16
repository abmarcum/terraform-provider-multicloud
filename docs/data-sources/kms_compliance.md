---
# subcategory: "Data Sources"
page_title: "multicloud_kms_compliance Data Source - terraform-provider-multicloud"
description: |-
  Validates Customer-Managed KMS Key (CMK) usage and automated 90-day key rotation compliance across AWS, GCP, and Azure.
---

# multicloud_kms_compliance (Data Source)

Exposes the provider's KMS compliance verifier as a Terraform data source for policy-as-code assertions on Customer-Managed Key (CMK) usage and 90-day rotation.

## Example Usage

```hcl
data "multicloud_kms_compliance" "db_key" {
  provider_type    = "aws"
  resource_name    = "prod-orders-db"
  kms_key_arn      = "arn:aws:kms:us-west-2:123456789012:key/abcd-1234"
  rotation_enabled = true
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider (`'aws'`, `'gcp'`, or `'azure'`).
- `resource_name` (String) Target resource name being verified.

### Optional
- `kms_key_arn` (String) Customer-managed KMS key ARN or resource URI.
- `rotation_enabled` (Bool) Whether 90-day automated rotation is enabled.

### Read-Only
- `id` (String) Unique identifier for the compliance check.
- `compliant` (Bool) True if using a CMK with automated rotation enabled.
- `is_cmk` (Bool) True if a customer-managed key ARN/URI was supplied.
- `violation` (String) Violation description, or empty string when compliant.
