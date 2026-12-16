---
# subcategory: "Database"
page_title: "multicloud_graph_database Resource - terraform-provider-multicloud"
description: |-
  Unified Managed Graph Database supporting AWS Neptune, GCP Spanner Graph, and Azure Cosmos DB for Gremlin.
---

# multicloud_graph_database (Resource)

Unified Managed Graph Database supporting AWS Neptune, GCP Spanner Graph, and Azure Cosmos DB for Gremlin.

## Cloud Targets
- **AWS Target:** aws_neptune_cluster
- **GCP Target:** Spanner Graph
- **Azure Target:** Cosmos DB Gremlin API

## How It Works

The `multicloud_graph_database` resource provisions managed property-graph clusters supporting Gremlin, openCypher, and GQL with mandatory encryption at rest.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_graph_database" "basic" {
  provider_type      = "aws"
  database_name      = "fraud-detection-graph"
  query_language     = "opencypher"
  size_tier          = "medium"
  encryption_enabled = true
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_graph_database" "azure_advanced" {
  provider_type         = "azure"
  database_name         = "knowledge-graph-cosmos"
  query_language        = "gremlin"
  size_tier             = "large"
  encryption_enabled    = true
  backup_retention_days = 14
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `database_name` (String, Required) Graph database identifier.
- `query_language` (String, Optional) 'gremlin', 'opencypher', or 'gql'.
- `size_tier` (String, Optional) Compute tier.
- `encryption_enabled` (Bool, Optional) Enable encryption at rest.
- `backup_retention_days` (Int64, Optional) Snapshot retention days.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
