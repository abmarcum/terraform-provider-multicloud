---
# subcategory: "Data Sources"
page_title: "multicloud_region_map Data Source - terraform-provider-multicloud"
description: |-
  Translates logical multi-cloud region identifiers into canonical AWS, GCP, and Azure regions and availability zones.
---

# multicloud_region_map (Data Source)

Translates logical region names (`us-east`, `us-west`, `us-central`, `eu-west`, `eu-central`, `uk-south`, `ap-southeast`, `ap-northeast`, `ap-south`, `sa-east`) into canonical AWS, GCP, and Azure region codes and availability zones.

## Example Usage

```hcl
data "multicloud_region_map" "primary" {
  logical_region = "us-east"
}

output "canonical_regions" {
  value = {
    aws   = data.multicloud_region_map.primary.aws_region
    gcp   = data.multicloud_region_map.primary.gcp_region
    azure = data.multicloud_region_map.primary.azure_region
  }
}
```

## Schema Attributes

### Required
- `logical_region` (String) Logical region key (e.g., `'us-east'`, `'eu-west'`).

### Read-Only
- `id` (String) Unique identifier for the mapping.
- `aws_region` (String) Canonical AWS region code.
- `gcp_region` (String) Canonical GCP region code.
- `azure_region` (String) Canonical Azure region code.
- `aws_zones` (List[String]) AWS availability zones.
- `gcp_zones` (List[String]) GCP availability zones.
- `azure_zones` (List[String]) Azure availability zones.
