---
# subcategory: "Networking"
page_title: "multicloud_private_service Resource - terraform-provider-multicloud"
description: |-
  Unified Private Service Publisher supporting AWS PrivateLink Endpoint Services, GCP Private Service Connect, and Azure Private Link Services.
---

# multicloud_private_service (Resource)

Unified Private Service Publisher supporting AWS PrivateLink Endpoint Services, GCP Private Service Connect, and Azure Private Link Services.

## Cloud Targets
- **AWS Target:** aws_vpc_endpoint_service
- **GCP Target:** google_compute_service_attachment
- **Azure Target:** azurerm_private_link_service

## How It Works

The `multicloud_private_service` resource publishes internal services privately across VPC/account boundaries without traversing the public internet.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_private_service" "basic" {
  provider_type           = "aws"
  service_name            = "payments-privatelink-svc"
  target_load_balancer_id = "arn:aws:elasticloadbalancing:us-west-2:123456789012:loadbalancer/net/payments-nlb/1234"
  acceptance_required     = true
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_private_service" "gcp_advanced" {
  provider_type           = "gcp"
  service_name            = "analytics-psc-attachment"
  target_load_balancer_id = "projects/my-proj/regions/us-central1/forwardingRules/internal-ilb"
  acceptance_required     = true
  allowed_principals      = ["consumer-project-a", "consumer-project-b"]
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `service_name` (String, Required) Published service identifier.
- `target_load_balancer_id` (String, Required) Backing internal load balancer ID.
- `acceptance_required` (Bool, Optional) Require explicit producer approval.
- `allowed_principals` (List[String], Optional) Permitted consumer account/project IDs.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
