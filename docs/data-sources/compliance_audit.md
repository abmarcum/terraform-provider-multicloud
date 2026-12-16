---
# subcategory: "Data Sources"
page_title: "multicloud_compliance_audit Data Source - terraform-provider-multicloud"
description: |-
  Evaluates a unified resource configuration against CIS Benchmarks, SOC 2 controls, built-in security policies, and optional OPA Rego rules.
---

# multicloud_compliance_audit (Data Source)

Runs CIS Benchmark auditing, built-in policy validation, and optional OPA Rego rule evaluation during `terraform plan` and exposes structured pass/fail compliance results in HCL.

## Example Usage

```hcl
data "multicloud_compliance_audit" "bucket_check" {
  provider_type      = "aws"
  resource_type      = "storage_bucket"
  resource_name      = "prod-ledger-bucket"
  is_public          = false
  encryption_enabled = true
  rego_policy        = "require_encryption"
}

output "bucket_compliant" {
  value = data.multicloud_compliance_audit.bucket_check.compliant
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider (`'aws'`, `'gcp'`, or `'azure'`).
- `resource_type` (String) Unified resource type.
- `resource_name` (String) Name of the resource being audited.

### Optional
- `is_public` (Bool) Whether the resource is publicly accessible.
- `encryption_enabled` (Bool) Whether encryption at rest is enabled.
- `rego_policy` (String) Optional named OPA rule or inline Rego module.

### Read-Only
- `id` (String) Unique identifier for the audit evaluation.
- `compliant` (Bool) True when zero findings are detected.
- `finding_count` (Int64) Number of findings returned.
- `findings` (List[String]) Human-readable violation messages.
