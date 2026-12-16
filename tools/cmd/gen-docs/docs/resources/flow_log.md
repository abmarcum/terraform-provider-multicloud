---
# subcategory: "Networking"
page_title: "multicloud_flow_log Resource - terraform-provider-multicloud"
description: |-
  Unified VPC Flow Log supporting AWS VPC Flow Logs, GCP VPC Flow Logs, and Azure Network Watcher Flow Logs.
---

# multicloud_flow_log (Resource)

Unified VPC Flow Log supporting AWS VPC Flow Logs, GCP VPC Flow Logs, and Azure Network Watcher Flow Logs.

## Cloud Targets
- **AWS Target:** aws_flow_log
- **GCP Target:** VPC Flow Logs
- **Azure Target:** azurerm_network_watcher_flow_log

## How It Works

The `multicloud_flow_log` resource captures IP traffic telemetry across virtual networks and subnets and streams records to object storage or log workspaces for security analytics.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_flow_log" "basic" {
  provider_type   = "aws"
  log_name        = "prod-vpc-flow-logs"
  network_id      = "vpc-0123456789abcdef0"
  destination_uri = "s3://company-flow-logs"
  traffic_type    = "ALL"
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_flow_log" "gcp_advanced" {
  provider_type            = "gcp"
  log_name                 = "gke-subnet-flows"
  network_id               = "projects/my-proj/regions/us-central1/subnetworks/gke-subnet"
  destination_uri          = "gs://company-flow-logs-gcp"
  traffic_type             = "ALL"
  aggregation_interval_sec = 60
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `log_name` (String, Required) Flow log identifier.
- `network_id` (String, Required) Target VPC/VNet or subnet ID.
- `destination_uri` (String, Required) Destination bucket or log workspace URI.
- `traffic_type` (String, Optional) 'ALL', 'ACCEPT', or 'REJECT'.
- `aggregation_interval_sec` (Int64, Optional) Aggregation interval in seconds.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
