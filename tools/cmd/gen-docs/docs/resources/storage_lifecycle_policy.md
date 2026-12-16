---
# subcategory: "Storage"
page_title: "multicloud_storage_lifecycle_policy Resource - terraform-provider-multicloud"
description: |-
  Unified Object Storage Lifecycle Policy supporting AWS S3 Lifecycle Rules, GCP GCS Object Lifecycle, and Azure Blob Management Policies.
---

# multicloud_storage_lifecycle_policy (Resource)

Unified Object Storage Lifecycle Policy supporting AWS S3 Lifecycle Rules, GCP GCS Object Lifecycle, and Azure Blob Management Policies.

## Cloud Targets
- **AWS Target:** aws_s3_bucket_lifecycle_configuration
- **GCP Target:** GCS lifecycle_rule
- **Azure Target:** azurerm_storage_management_policy

## How It Works

The `multicloud_storage_lifecycle_policy` resource automates archival storage tier transitions and object expiration for FinOps storage cost governance.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_storage_lifecycle_policy" "basic" {
  provider_type        = "aws"
  policy_name          = "archive-logs-90d"
  bucket_name          = "prod-app-logs"
  transition_days      = 90
  target_storage_class = "GLACIER"
  expiration_days      = 365
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_storage_lifecycle_policy" "gcp_advanced" {
  provider_type        = "gcp"
  policy_name          = "coldline-backups"
  bucket_name          = "prod-gcs-backups"
  transition_days      = 30
  target_storage_class = "COLDLINE"
  expiration_days      = 730
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `policy_name` (String, Required) Lifecycle policy identifier.
- `bucket_name` (String, Required) Target storage bucket name.
- `transition_days` (Int64, Optional) Days before transitioning to archive tier.
- `target_storage_class` (String, Optional) 'GLACIER', 'ARCHIVE', or 'COLDLINE'.
- `expiration_days` (Int64, Optional) Days before object expiration.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
