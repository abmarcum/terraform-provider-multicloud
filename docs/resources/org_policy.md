---
# subcategory: "IAM & Identity"
page_title: "multicloud_org_policy Resource - terraform-provider-multicloud"
description: |-
  Unified Organization Policy supporting AWS Organizations SCPs, GCP Organization Policies, and Azure Policy Assignments.
---

# multicloud_org_policy (Resource)

Unified Organization Policy supporting AWS Organizations SCPs, GCP Organization Policies, and Azure Policy Assignments.

## Cloud Targets
- **AWS Target:** aws_organizations_policy
- **GCP Target:** google_org_policy_policy
- **Azure Target:** azurerm_policy_assignment

## How It Works

The `multicloud_org_policy` resource enforces organization-wide guardrails (region restrictions, encryption mandates, service allowlists) across AWS Organizations, GCP Org Policies, and Azure Policy.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_org_policy" "basic" {
  provider_type    = "aws"
  policy_name      = "restrict-regions-scp"
  target_scope     = "ou-abcd-12345678"
  policy_document  = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
  enforcement_mode = "ENFORCE"
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_org_policy" "gcp_advanced" {
  provider_type    = "gcp"
  policy_name      = "disable-serial-port"
  target_scope     = "folders/1234567890"
  policy_document  = "{\"constraint\":\"constraints/compute.disableSerialPortAccess\",\"enforce\":true}"
  enforcement_mode = "ENFORCE"
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `policy_name` (String, Required) Policy identifier.
- `target_scope` (String, Required) Target organization, OU, folder, project, or subscription.
- `policy_document` (String, Required) JSON/YAML policy rule document.
- `enforcement_mode` (String, Optional) 'ENFORCE' or 'DRY_RUN'.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
