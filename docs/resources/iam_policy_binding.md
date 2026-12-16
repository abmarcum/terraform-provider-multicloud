---
# subcategory: "IAM & Identity"
page_title: "multicloud_iam_policy_binding Resource - terraform-provider-multicloud"
description: |-
  Unified IAM Policy Binding supporting AWS IAM Role Policy Attachments, GCP IAM Member Bindings, and Azure Role Assignments.
---

# multicloud_iam_policy_binding (Resource)

Unified IAM Policy Binding supporting AWS IAM Role Policy Attachments, GCP IAM Member Bindings, and Azure Role Assignments.

## Cloud Targets
- **AWS Target:** aws_iam_role_policy_attachment
- **GCP Target:** google_project_iam_member
- **Azure Target:** azurerm_role_assignment

## How It Works

The `multicloud_iam_policy_binding` resource attaches least-privilege roles and optional conditional access expressions to cloud identities across AWS IAM, GCP IAM, and Azure RBAC.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_iam_policy_binding" "basic" {
  provider_type = "aws"
  binding_name  = "app-storage-reader"
  principal     = "arn:aws:iam::123456789012:role/app-role"
  role_id       = "arn:aws:iam::aws:policy/AmazonS3ReadOnlyAccess"
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_iam_policy_binding" "gcp_advanced" {
  provider_type        = "gcp"
  binding_name         = "scoped-bucket-viewer"
  principal            = "serviceAccount:app@my-proj.iam.gserviceaccount.com"
  role_id              = "roles/storage.objectViewer"
  scope                = "projects/my-proj"
  condition_expression = "resource.name.startsWith('projects/_/buckets/prod-')"
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `binding_name` (String, Required) Unique identifier name for the binding.
- `principal` (String, Required) Identity principal (role ARN, service account email, or managed identity ID).
- `role_id` (String, Required) Policy ARN, IAM role name, or Azure role definition ID.
- `scope` (String, Optional) Target resource, project, or subscription scope.
- `condition_expression` (String, Optional) Conditional access expression.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
