---
# subcategory: "Data Sources"
page_title: "multicloud_instance_types Data Source - terraform-provider-multicloud"
description: |-
  Resolves vCPU, memory, and CPU/GPU architecture requirements into native AWS, GCP, and Azure instance type SKUs.
---

# multicloud_instance_types (Data Source)

Resolves compute sizing and architecture requirements (`x86_64`, `arm64`, `gpu`) into native cloud instance SKUs and estimates on-demand monthly USD cost.

## Example Usage

```hcl
data "multicloud_instance_types" "arm_workers" {
  provider_type = "aws"
  min_vcpus     = 4
  min_memory_gb = 16
  architecture  = "arm64"
}

output "recommended_sku" {
  value = data.multicloud_instance_types.arm_workers.recommended_type
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider (`'aws'`, `'gcp'`, or `'azure'`).

### Optional
- `min_vcpus` (Int64) Minimum required vCPU cores.
- `min_memory_gb` (Int64) Minimum required memory in GiB.
- `architecture` (String) Target architecture (`'x86_64'`, `'arm64'`, or `'gpu'`).

### Read-Only
- `id` (String) Unique query identifier.
- `recommended_type` (String) Lowest-cost matching native SKU.
- `instance_types` (List[String]) All matching native SKUs.
- `monthly_cost_usd` (Float64) Estimated monthly USD cost for `recommended_type`.
