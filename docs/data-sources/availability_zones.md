---
# subcategory: "Data Sources"
page_title: "multicloud_availability_zones Data Source - terraform-provider-multicloud"
description: |-
  Lists available availability zones for a target cloud provider and region across AWS, GCP, and Azure.
---

# multicloud_availability_zones (Data Source)

Returns the list of availability zone identifiers for any target `provider_type` and `region`.

## Example Usage

```hcl
data "multicloud_availability_zones" "primary" {
  provider_type = "gcp"
  region        = "us-central1"
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider (`'aws'`, `'gcp'`, or `'azure'`).
- `region` (String) Target cloud region code.

### Read-Only
- `id` (String) Unique query identifier.
- `zones` (List[String]) List of availability zone identifiers.
- `zone_count` (Int64) Number of availability zones returned.
