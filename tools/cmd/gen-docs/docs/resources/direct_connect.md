---
# subcategory: "Networking"
page_title: "multicloud_direct_connect Resource - terraform-provider-multicloud"
description: |-
  Unified Dedicated Hybrid Interconnect supporting AWS Direct Connect, GCP Cloud Interconnect, and Azure ExpressRoute.
---

# multicloud_direct_connect (Resource)

Unified Dedicated Hybrid Interconnect supporting AWS Direct Connect, GCP Cloud Interconnect, and Azure ExpressRoute.

## Cloud Targets
- **AWS Target:** aws_dx_connection
- **GCP Target:** google_compute_interconnect_attachment
- **Azure Target:** azurerm_express_route_circuit

## How It Works

The `multicloud_direct_connect` resource provisions dedicated private fiber interconnects with BGP routing between on-premises colocation facilities and cloud VPCs/VNets.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_direct_connect" "basic" {
  provider_type   = "aws"
  connection_name = "dc-equinix-ch1"
  bandwidth_gbps  = 10
  location        = "EqCH1"
  vlan_id         = 100
  bgp_asn         = 65001
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_direct_connect" "azure_advanced" {
  provider_type   = "azure"
  connection_name = "er-chicago-primary"
  bandwidth_gbps  = 10
  location        = "Chicago"
  bgp_asn         = 65002
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `connection_name` (String, Required) Interconnect identifier.
- `bandwidth_gbps` (Int64, Required) Circuit bandwidth in Gbps.
- `location` (String, Required) Peering colocation PoP.
- `vlan_id` (Int64, Optional) IEEE 802.1Q VLAN tag.
- `bgp_asn` (Int64, Optional) Customer BGP ASN.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
