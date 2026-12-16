---
# subcategory: "Compute"
page_title: "multicloud_spot_pool Resource - terraform-provider-multicloud"
description: |-
  Unified Spot Compute Pool supporting AWS EC2 Fleet Spot, GCP Spot MIGs, and Azure Spot VM Scale Sets.
---

# multicloud_spot_pool (Resource)

Unified Spot Compute Pool supporting AWS EC2 Fleet Spot, GCP Spot MIGs, and Azure Spot VM Scale Sets.

## Cloud Targets
- **AWS Target:** aws_ec2_fleet
- **GCP Target:** Spot Managed Instance Group
- **Azure Target:** Spot VM Scale Set

## How It Works

The `multicloud_spot_pool` resource provisions diversified preemptible/spot compute fleets with price caps and capacity-optimized placement across AWS, GCP, and Azure.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_spot_pool" "basic" {
  provider_type       = "aws"
  pool_name           = "ci-runners-spot"
  instance_types      = ["t4g.large", "m7g.large", "c7g.large"]
  target_capacity     = 10
  max_price_usd       = 0.05
  allocation_strategy = "price-capacity-optimized"
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_spot_pool" "gcp_advanced" {
  provider_type   = "gcp"
  pool_name       = "render-farm-spot"
  instance_types  = ["n2-standard-4", "e2-standard-4"]
  target_capacity = 25
  max_price_usd   = 0.08
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `pool_name` (String, Required) Spot pool identifier.
- `instance_types` (List[String], Required) Candidate SKUs.
- `target_capacity` (Int64, Optional) Desired capacity.
- `max_price_usd` (Float64, Optional) Max hourly bid in USD.
- `allocation_strategy` (String, Optional) Placement strategy.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
