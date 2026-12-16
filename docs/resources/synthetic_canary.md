---
# subcategory: "Observability"
page_title: "multicloud_synthetic_canary Resource - terraform-provider-multicloud"
description: |-
  Unified Synthetic Monitoring Canary supporting AWS CloudWatch Synthetics, GCP Cloud Monitoring Uptime Checks, and Azure Application Insights Standard Tests.
---

# multicloud_synthetic_canary (Resource)

Unified Synthetic Monitoring Canary supporting AWS CloudWatch Synthetics, GCP Cloud Monitoring Uptime Checks, and Azure Application Insights Standard Tests.

## Cloud Targets
- **AWS Target:** aws_synthetics_canary
- **GCP Target:** google_monitoring_uptime_check_config
- **Azure Target:** azurerm_application_insights_standard_web_test

## How It Works

The `multicloud_synthetic_canary` resource executes scheduled synthetic availability and multi-step HTTP probes against critical endpoints with pre-apply secret scanning on probe scripts.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_synthetic_canary" "basic" {
  provider_type    = "aws"
  canary_name      = "checkout-health-canary"
  target_url       = "https://api.example.com/healthz"
  schedule_minutes = 5
  timeout_seconds  = 15
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_synthetic_canary" "gcp_advanced" {
  provider_type    = "gcp"
  canary_name      = "global-login-uptime"
  target_url       = "https://auth.example.com/ready"
  schedule_minutes = 1
  timeout_seconds  = 10
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `canary_name` (String, Required) Canary identifier.
- `target_url` (String, Required) Probed HTTPS URL.
- `schedule_minutes` (Int64, Optional) Interval in minutes.
- `script_content` (String, Optional) Custom synthetic probe script.
- `timeout_seconds` (Int64, Optional) Timeout in seconds.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
