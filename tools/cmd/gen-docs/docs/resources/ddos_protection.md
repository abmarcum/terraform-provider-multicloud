---
# subcategory: "Security"
page_title: "multicloud_ddos_protection Resource - terraform-provider-multicloud"
description: |-
  Unified DDoS Protection Plan supporting AWS Shield Advanced, GCP Cloud Armor Managed Protection, and Azure DDoS Network Protection.
---

# multicloud_ddos_protection (Resource)

Unified DDoS Protection Plan supporting AWS Shield Advanced, GCP Cloud Armor Managed Protection, and Azure DDoS Network Protection.

## Cloud Targets
- **AWS Target:** aws_shield_protection
- **GCP Target:** google_compute_security_policy
- **Azure Target:** azurerm_network_ddos_protection_plan

## How It Works

The `multicloud_ddos_protection` resource enables always-on volumetric and Layer 7 DDoS mitigation for internet-facing workloads across AWS Shield, GCP Cloud Armor, and Azure DDoS Protection.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_ddos_protection" "basic" {
  provider_type   = "aws"
  plan_name       = "prod-edge-shield"
  protection_tier = "advanced"
  auto_mitigation = true
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_ddos_protection" "azure_advanced" {
  provider_type      = "azure"
  plan_name          = "vnet-ddos-plan"
  target_resource_id = "/subscriptions/00000000/resourceGroups/net-rg/providers/Microsoft.Network/virtualNetworks/prod-vnet"
  protection_tier    = "advanced"
  auto_mitigation    = true
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `plan_name` (String, Required) DDoS protection plan identifier.
- `target_resource_id` (String, Optional) Target VPC, load balancer, or public IP ID.
- `protection_tier` (String, Optional) Protection tier ('standard' or 'advanced').
- `auto_mitigation` (Bool, Optional) Enable automated mitigation.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
