---
# subcategory: "Disaster Recovery"
page_title: "multicloud_backup_plan Resource - terraform-provider-multicloud"
description: |-
  Unified Automated Backup Plan supporting AWS Backup Plans, GCP Backup & DR Plans, and Azure Data Protection Backup Policies.
---

# multicloud_backup_plan (Resource)

Unified Automated Backup Plan supporting AWS Backup Plans, GCP Backup & DR Plans, and Azure Data Protection Backup Policies.

## Cloud Targets
- **AWS Target:** aws_backup_plan
- **GCP Target:** google_backup_dr_backup_plan
- **Azure Target:** azurerm_data_protection_backup_policy

## How It Works

The `multicloud_backup_plan` resource defines scheduled snapshot policies, retention windows, and optional cross-region DR copies targeting a `multicloud_backup_vault`.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_backup_plan" "basic" {
  provider_type     = "aws"
  plan_name         = "daily-prod-backup"
  vault_name        = "prod-dr-vault"
  schedule_cron     = "0 3 * * *"
  retention_days    = 35
  cross_region_copy = true
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_backup_plan" "gcp_advanced" {
  provider_type     = "gcp"
  plan_name         = "weekly-compliance-backup"
  vault_name        = "compliance-vault-gcp"
  schedule_cron     = "0 4 * * 0"
  retention_days    = 365
  cross_region_copy = true
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `plan_name` (String, Required) Backup plan identifier.
- `vault_name` (String, Required) Target backup vault name.
- `schedule_cron` (String, Required) Cron schedule expression.
- `retention_days` (Int64, Optional) Recovery point retention days.
- `cross_region_copy` (Bool, Optional) Replicate snapshots across regions.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
