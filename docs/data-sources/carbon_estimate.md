---
# subcategory: "Data Sources"
page_title: "multicloud_carbon_estimate Data Source - terraform-provider-multicloud"
description: |-
  Estimates monthly regional carbon emissions (kg CO2eq) and suggests lower-carbon cloud regions for GreenOps placement decisions.
---

# multicloud_carbon_estimate (Data Source)

Calculates estimated monthly operational carbon footprint (`kg CO2eq`), regional grid carbon intensity (`gCO2eq/kWh`), renewable energy percentage, and recommends a lower-carbon region on the same cloud provider.

## Example Usage

```hcl
data "multicloud_carbon_estimate" "gpu_greenops" {
  provider_type = "aws"
  region        = "us-east-1"
  resource_type = "gpu_cluster"
  size_tier     = "large"
}

output "greener_region" {
  value = data.multicloud_carbon_estimate.gpu_greenops.greener_region_suggestion
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider (`'aws'`, `'gcp'`, or `'azure'`).
- `region` (String) Target cloud region code.
- `resource_type` (String) Unified resource type.

### Optional
- `size_tier` (String) Workload size tier (`'small'`, `'medium'`, `'large'`).

### Read-Only
- `id` (String) Unique query identifier.
- `grid_carbon_intensity` (Float64) Regional grid carbon intensity (`gCO2eq/kWh`).
- `estimated_monthly_kg_co2` (Float64) Estimated monthly operational emissions in `kg CO2eq`.
- `renewable_energy_pct` (Float64) Estimated regional renewable energy share (0–100).
- `greener_region_suggestion` (String) Recommended lower-carbon region on the same cloud provider.
