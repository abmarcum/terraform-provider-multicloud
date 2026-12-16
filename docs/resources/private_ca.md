---
# subcategory: "Security"
page_title: "multicloud_private_ca Resource - terraform-provider-multicloud"
description: |-
  Unified Private Certificate Authority supporting AWS Private CA, GCP Certificate Authority Service, and Azure Key Vault Managed HSM CA.
---

# multicloud_private_ca (Resource)

Unified Private Certificate Authority supporting AWS Private CA, GCP Certificate Authority Service, and Azure Key Vault Managed HSM CA.

## Cloud Targets
- **AWS Target:** aws_acmpca_certificate_authority
- **GCP Target:** google_privateca_certificate_authority
- **Azure Target:** Key Vault Managed HSM CA

## How It Works

The `multicloud_private_ca` resource provisions managed internal X.509 certificate authorities for mTLS, workload identity, and internal PKI across AWS, GCP, and Azure.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_private_ca" "basic" {
  provider_type = "gcp"
  ca_name       = "internal-mesh-ca"
  common_name   = "internal.example.com"
  key_algorithm = "EC_P256"
  ca_type       = "SUBORDINATE"
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_private_ca" "aws_advanced" {
  provider_type = "aws"
  ca_name       = "corp-root-ca"
  common_name   = "Corp Root CA"
  key_algorithm = "EC_P384"
  validity_days = 3650
  ca_type       = "ROOT"
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `ca_name` (String, Required) Private CA identifier.
- `common_name` (String, Required) X.509 Common Name (CN).
- `key_algorithm` (String, Optional) Key algorithm ('RSA_2048', 'EC_P256', 'EC_P384').
- `validity_days` (Int64, Optional) Certificate lifetime in days.
- `ca_type` (String, Optional) 'ROOT' or 'SUBORDINATE'.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
