---
# subcategory: "Data Sources"
page_title: "multicloud_ip_ranges Data Source - terraform-provider-multicloud"
description: |-
  Returns published IPv4 and IPv6 CIDR ranges for AWS, GCP, and Azure services to support firewall and egress allowlisting.
---

# multicloud_ip_ranges (Data Source)

Returns published IPv4 and IPv6 CIDR prefixes for AWS, GCP, and Azure compute, storage, and API services.

## Example Usage

```hcl
data "multicloud_ip_ranges" "aws_s3" {
  provider_type = "aws"
  region        = "us-west-2"
  service       = "storage"
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider (`'aws'`, `'gcp'`, or `'azure'`).

### Optional
- `region` (String) Optional cloud region filter.
- `service` (String) Optional service filter (`'compute'`, `'storage'`, `'api'`, or `'all'`).

### Read-Only
- `id` (String) Unique query identifier.
- `cidr_blocks` (List[String]) Published IPv4 CIDR blocks.
- `ipv6_cidr_blocks` (List[String]) Published IPv6 CIDR blocks.
