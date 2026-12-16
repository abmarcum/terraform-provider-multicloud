---
# subcategory: "Observability"
page_title: "multicloud_notification_channel Resource - terraform-provider-multicloud"
description: |-
  Unified Alert Notification Channel supporting AWS SNS Subscriptions/Chatbot, GCP Cloud Monitoring Notification Channels, and Azure Monitor Action Groups.
---

# multicloud_notification_channel (Resource)

Unified Alert Notification Channel supporting AWS SNS Subscriptions/Chatbot, GCP Cloud Monitoring Notification Channels, and Azure Monitor Action Groups.

## Cloud Targets
- **AWS Target:** aws_sns_topic_subscription
- **GCP Target:** google_monitoring_notification_channel
- **Azure Target:** azurerm_monitor_action_group

## How It Works

The `multicloud_notification_channel` resource routes metric, budget, and security alerts to email, Slack, PagerDuty, or HTTPS webhooks across AWS, GCP, and Azure.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_notification_channel" "basic" {
  provider_type = "gcp"
  channel_name  = "sre-oncall-email"
  channel_type  = "email"
  endpoint      = "sre-alerts@example.com"
  enabled       = true
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_notification_channel" "azure_advanced" {
  provider_type = "azure"
  channel_name  = "ops-webhook-action-group"
  channel_type  = "webhook"
  endpoint      = "https://alerts.example.com/hooks/multicloud"
  enabled       = true
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `channel_name` (String, Required) Notification channel identifier.
- `channel_type` (String, Required) 'email', 'slack', 'pagerduty', or 'webhook'.
- `endpoint` (String, Required) Destination address or HTTPS webhook URL.
- `enabled` (Bool, Optional) Enable delivery.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
