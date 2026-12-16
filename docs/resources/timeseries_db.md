---
# subcategory: "Database"
page_title: "multicloud_timeseries_db Resource - terraform-provider-multicloud"
description: |-
  Unified Time-Series Database supporting AWS Timestream, GCP Bigtable Time-Series, and Azure Data Explorer (Kusto).
---

# multicloud_timeseries_db (Resource)

Unified Time-Series Database supporting AWS Timestream, GCP Bigtable Time-Series, and Azure Data Explorer (Kusto).

## Cloud Targets
- **AWS Target:** aws_timestreamwrite_database
- **GCP Target:** Bigtable Time-Series
- **Azure Target:** azurerm_kusto_cluster

## How It Works

The `multicloud_timeseries_db` resource provisions high-ingest time-series databases with hot memory and cold storage retention tiers for IoT and observability telemetry.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_timeseries_db" "basic" {
  provider_type          = "aws"
  database_name          = "iot-sensor-metrics"
  memory_retention_hours = 24
  retention_days         = 365
  encryption_enabled     = true
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_timeseries_db" "azure_advanced" {
  provider_type      = "azure"
  database_name      = "telemetry-kusto-db"
  retention_days     = 180
  encryption_enabled = true
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `database_name` (String, Required) Time-series database identifier.
- `retention_days` (Int64, Optional) Cold storage retention days.
- `memory_retention_hours` (Int64, Optional) Hot in-memory retention hours.
- `encryption_enabled` (Bool, Optional) Enable encryption at rest.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
