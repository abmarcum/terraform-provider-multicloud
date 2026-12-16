---
# subcategory: "Analytics"
page_title: "multicloud_data_catalog Resource - terraform-provider-multicloud"
description: |-
  Unified Enterprise Data Catalog supporting AWS Glue Data Catalog, GCP Dataplex, and Azure Microsoft Purview.
---

# multicloud_data_catalog (Resource)

Unified Enterprise Data Catalog supporting AWS Glue Data Catalog, GCP Dataplex, and Azure Microsoft Purview.

## Cloud Targets
- **AWS Target:** aws_glue_catalog_database
- **GCP Target:** google_dataplex_lake
- **Azure Target:** azurerm_purview_account

## How It Works

The `multicloud_data_catalog` resource provisions unified schema registries and data lake governance catalogs with encryption at rest across AWS Glue, GCP Dataplex, and Azure Purview.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_data_catalog" "basic" {
  provider_type      = "aws"
  catalog_name       = "enterprise_lake_catalog"
  location_uri       = "s3://company-data-lake/curated/"
  encryption_enabled = true
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_data_catalog" "gcp_advanced" {
  provider_type      = "gcp"
  catalog_name       = "analytics-dataplex-lake"
  description        = "Unified governed data mesh"
  location_uri       = "gs://company-data-lake-gcp/"
  encryption_enabled = true
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `catalog_name` (String, Required) Data catalog identifier.
- `description` (String, Optional) Catalog description.
- `location_uri` (String, Optional) Root data lake URI.
- `encryption_enabled` (Bool, Optional) Enable KMS encryption.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
