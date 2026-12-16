---
# subcategory: "Networking"
page_title: "multicloud_ingress_certificate_map Resource - terraform-provider-multicloud"
description: |-
  Unified Ingress TLS Certificate Mapping supporting AWS ALB Listener Certificates, GCP Certificate Manager Maps, and Azure Front Door/App Gateway TLS Bindings.
---

# multicloud_ingress_certificate_map (Resource)

Unified Ingress TLS Certificate Mapping supporting AWS ALB Listener Certificates, GCP Certificate Manager Maps, and Azure Front Door/App Gateway TLS Bindings.

## Cloud Targets
- **AWS Target:** ALB Listener Certificate
- **GCP Target:** google_certificate_manager_certificate_map
- **Azure Target:** App Gateway / Front Door TLS Binding

## How It Works

The `multicloud_ingress_certificate_map` resource binds managed TLS certificates to SNI hostnames and enforces minimum TLS versions on edge load balancers.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_ingress_certificate_map" "basic" {
  provider_type    = "gcp"
  map_name         = "api-tls-map"
  hostname         = "api.example.com"
  certificate_id   = "projects/my-proj/locations/global/certificates/api-cert"
  load_balancer_id = "projects/my-proj/global/targetHttpsProxies/api-proxy"
  min_tls_version  = "TLSv1.3"
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_ingress_certificate_map" "aws_advanced" {
  provider_type    = "aws"
  map_name         = "checkout-alb-tls"
  hostname         = "checkout.example.com"
  certificate_id   = "arn:aws:acm:us-west-2:123456789012:certificate/abcd-1234"
  load_balancer_id = "arn:aws:elasticloadbalancing:us-west-2:123456789012:listener/app/web/1234/5678"
  min_tls_version  = "TLSv1.3"
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `map_name` (String, Required) Certificate mapping identifier.
- `hostname` (String, Required) SNI FQDN hostname.
- `certificate_id` (String, Required) Managed TLS certificate ID.
- `load_balancer_id` (String, Required) Target load balancer or listener ID.
- `min_tls_version` (String, Optional) Minimum TLS version ('TLSv1.2' or 'TLSv1.3').
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
