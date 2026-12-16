---
# subcategory: "Database"
page_title: "multicloud_db_read_replica Resource - terraform-provider-multicloud"
description: |-
  Unified Relational Database Read Replica supporting AWS RDS Read Replicas, GCP Cloud SQL Read Replicas, and Azure Flexible Server Replicas.
---

# multicloud_db_read_replica (Resource)

Unified Relational Database Read Replica supporting AWS RDS Read Replicas, GCP Cloud SQL Read Replicas, and Azure Flexible Server Replicas.

## Cloud Targets
- **AWS Target:** aws_db_instance (replicate_source_db)
- **GCP Target:** google_sql_database_instance (READ_REPLICA)
- **Azure Target:** PostgreSQL / MySQL Flexible Server Replica

## How It Works

The `multicloud_db_read_replica` resource provisions asynchronous read replicas for horizontal read scaling and cross-region disaster recovery while enforcing non-public access policies.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_db_read_replica" "basic" {
  provider_type       = "aws"
  replica_name        = "prod-orders-replica-east"
  source_db_id        = "prod-orders-db"
  size_tier           = "medium"
  publicly_accessible = false
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_db_read_replica" "gcp_advanced" {
  provider_type       = "gcp"
  replica_name        = "analytics-sql-replica"
  source_db_id        = "primary-postgres-sql"
  size_tier           = "large"
  publicly_accessible = false
  kms_key_id          = "projects/my-proj/locations/us-central1/keyRings/db/cryptoKeys/sql-key"
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `replica_name` (String, Required) Read replica identifier.
- `source_db_id` (String, Required) Primary database identifier.
- `size_tier` (String, Optional) Compute tier ('small', 'medium', 'large').
- `publicly_accessible` (Bool, Optional) Must remain false per security policy.
- `kms_key_id` (String, Optional) Customer-managed KMS key ID.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
