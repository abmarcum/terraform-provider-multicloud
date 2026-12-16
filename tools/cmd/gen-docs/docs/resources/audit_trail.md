---
# subcategory: "Security"
page_title: "multicloud_audit_trail Resource - terraform-provider-multicloud"
description: |-
  Unified Cloud Audit Trail supporting AWS CloudTrail, GCP Cloud Audit Log Sinks, and Azure Monitor Diagnostic Settings.
---

# multicloud_audit_trail (Resource)

Unified Cloud Audit Trail supporting AWS CloudTrail, GCP Cloud Audit Log Sinks, and Azure Monitor Diagnostic Settings.

## Cloud Targets
- **AWS Target:** aws_cloudtrail
- **GCP Target:** google_logging_project_sink
- **Azure Target:** azurerm_monitor_diagnostic_setting

## How It Works

The `multicloud_audit_trail` resource provisions centralized, KMS-encrypted control-plane and data-plane audit trails across AWS CloudTrail, GCP Audit Sinks, and Azure Monitor.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_audit_trail" "basic" {
  provider_type         = "aws"
  trail_name            = "org-security-trail"
  destination_bucket    = "s3://company-audit-logs"
  include_global_events = true
  encryption_enabled    = true
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_audit_trail" "azure_advanced" {
  provider_type      = "azure"
  trail_name         = "subscription-audit-trail"
  destination_bucket = "/subscriptions/00000000/resourceGroups/sec-rg/providers/Microsoft.Storage/storageAccounts/auditstg"
  retention_days     = 365
  encryption_enabled = true
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `trail_name` (String, Required) Audit trail identifier.
- `destination_bucket` (String, Required) Target storage bucket or workspace URI.
- `include_global_events` (Bool, Optional) Capture global IAM/billing events.
- `retention_days` (Int64, Optional) Log retention window in days.
- `encryption_enabled` (Bool, Optional) Enable KMS encryption at rest.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
