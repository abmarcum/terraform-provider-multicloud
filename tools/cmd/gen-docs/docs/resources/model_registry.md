---
# subcategory: "Analytics"
page_title: "multicloud_model_registry Resource - terraform-provider-multicloud"
description: |-
  Unified ML Model Registry supporting AWS SageMaker Model Registry, GCP Vertex AI Model Registry, and Azure ML Registries.
---

# multicloud_model_registry (Resource)

Unified ML Model Registry supporting AWS SageMaker Model Registry, GCP Vertex AI Model Registry, and Azure ML Registries.

## Cloud Targets
- **AWS Target:** aws_sagemaker_model_package_group
- **GCP Target:** Vertex AI Model Registry
- **Azure Target:** Azure ML Registry

## How It Works

The `multicloud_model_registry` resource manages versioned, KMS-encrypted machine learning model artifacts and promotion lifecycles across AWS SageMaker, GCP Vertex AI, and Azure ML.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_model_registry" "basic" {
  provider_type      = "aws"
  registry_name      = "fraud-classifier-models"
  framework          = "pytorch"
  description        = "Production fraud scoring model lineage"
  encryption_enabled = true
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_model_registry" "gcp_advanced" {
  provider_type      = "gcp"
  registry_name      = "recommender-vertex-registry"
  framework          = "onnx"
  encryption_enabled = true
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `registry_name` (String, Required) Model registry identifier.
- `framework` (String, Optional) ML framework ('pytorch', 'tensorflow', 'onnx', 'xgboost').
- `description` (String, Optional) Registry description.
- `encryption_enabled` (Bool, Optional) Enable KMS encryption for model weights.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
