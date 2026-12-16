---
# subcategory: "Compute"
page_title: "multicloud_cron_job Resource - terraform-provider-multicloud"
description: |-
  Unified Scheduled Cron Job supporting AWS EventBridge Scheduler, GCP Cloud Scheduler, and Azure Container Apps Jobs.
---

# multicloud_cron_job (Resource)

Unified Scheduled Cron Job supporting AWS EventBridge Scheduler, GCP Cloud Scheduler, and Azure Container Apps Jobs.

## Cloud Targets
- **AWS Target:** aws_scheduler_schedule
- **GCP Target:** google_cloud_scheduler_job
- **Azure Target:** azurerm_container_app_job

## How It Works

The `multicloud_cron_job` resource configures managed serverless cron schedules that invoke HTTPS webhooks, queues, or functions across AWS, GCP, and Azure.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_cron_job" "basic" {
  provider_type   = "gcp"
  job_name        = "nightly-report-trigger"
  schedule_cron   = "0 2 * * *"
  target_endpoint = "https://api.example.com/internal/reports/run"
  http_method     = "POST"
  timezone        = "UTC"
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_cron_job" "aws_advanced" {
  provider_type   = "aws"
  job_name        = "hourly-cache-warmup"
  schedule_cron   = "0 * * * *"
  target_endpoint = "https://api.example.com/internal/warmup"
  http_method     = "POST"
  payload         = "{\"scope\":\"global\"}"
  timezone        = "America/Chicago"
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `job_name` (String, Required) Scheduled job identifier.
- `schedule_cron` (String, Required) Cron expression.
- `target_endpoint` (String, Required) Target HTTPS endpoint or queue URI.
- `http_method` (String, Optional) HTTP method ('POST', 'GET', 'PUT').
- `payload` (String, Optional) JSON request payload.
- `timezone` (String, Optional) IANA timezone.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
