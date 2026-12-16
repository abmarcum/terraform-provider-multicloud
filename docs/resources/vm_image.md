---
# subcategory: "Compute"
page_title: "multicloud_vm_image Resource - terraform-provider-multicloud"
description: |-
  Unified Golden VM Image supporting AWS AMI, GCP Compute Engine Images, and Azure Compute Gallery Images.
---

# multicloud_vm_image (Resource)

Unified Golden VM Image supporting AWS AMI, GCP Compute Engine Images, and Azure Compute Gallery Images.

## Cloud Targets
- **AWS Target:** aws_ami
- **GCP Target:** google_compute_image
- **Azure Target:** azurerm_shared_image

## How It Works

The `multicloud_vm_image` resource registers hardened, encrypted golden operating system images across AWS AMIs, GCP Compute Images, and Azure Compute Galleries.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_vm_image" "basic" {
  provider_type      = "aws"
  image_name         = "hardened-ubuntu-2404-arm64"
  source_image_uri   = "s3://golden-images/ubuntu-2404.raw"
  os_type            = "linux"
  architecture       = "arm64"
  encryption_enabled = true
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_vm_image" "azure_advanced" {
  provider_type      = "azure"
  image_name         = "cis-rhel9-base"
  source_image_uri   = "https://images.blob.core.windows.net/vhds/rhel9.vhd"
  os_type            = "linux"
  architecture       = "x86_64"
  encryption_enabled = true
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `image_name` (String, Required) Golden image identifier.
- `source_image_uri` (String, Required) Source snapshot, VHD, or storage URI.
- `os_type` (String, Optional) 'linux' or 'windows'.
- `architecture` (String, Optional) 'x86_64' or 'arm64'.
- `encryption_enabled` (Bool, Optional) Enable KMS encryption.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
