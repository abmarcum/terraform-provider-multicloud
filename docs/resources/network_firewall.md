---
# subcategory: "Networking"
page_title: "multicloud_network_firewall Resource - terraform-provider-multicloud"
description: |-
  Unified Stateful Network Firewall supporting AWS Network Firewall, GCP Cloud NGFW, and Azure Firewall.
---

# multicloud_network_firewall (Resource)

Unified Stateful Network Firewall supporting AWS Network Firewall, GCP Cloud NGFW, and Azure Firewall.

## Cloud Targets
- **AWS Target:** aws_networkfirewall_firewall
- **GCP Target:** google_network_security_firewall_endpoint
- **Azure Target:** azurerm_firewall

## How It Works

The `multicloud_network_firewall` resource deploys stateful L3-L7 deep packet inspection and threat-intelligence firewalls across AWS Network Firewall, GCP Cloud NGFW, and Azure Firewall.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_network_firewall" "basic" {
  provider_type     = "aws"
  firewall_name     = "egress-inspection-fw"
  network_id        = "vpc-0123456789abcdef0"
  logging_enabled   = true
  threat_intel_mode = "DENY"
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_network_firewall" "azure_advanced" {
  provider_type     = "azure"
  firewall_name     = "hub-azfw-prod"
  network_id        = "/subscriptions/00000000/resourceGroups/hub-rg/providers/Microsoft.Network/virtualNetworks/hub-vnet"
  policy_json       = "{\"allow_egress_domains\":[\"*.googleapis.com\"]}"
  logging_enabled   = true
  threat_intel_mode = "DENY"
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `firewall_name` (String, Required) Firewall identifier.
- `network_id` (String, Required) Protected virtual network ID.
- `policy_json` (String, Optional) Firewall inspection rule policy JSON.
- `logging_enabled` (Bool, Optional) Enable alert/flow logs.
- `threat_intel_mode` (String, Optional) 'ALERT', 'DENY', or 'OFF'.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
