---
# subcategory: "Analytics"
page_title: "multicloud_ai_guardrail Resource - terraform-provider-multicloud"
description: |-
  Unified AI Safety Guardrail supporting AWS Bedrock Guardrails, GCP Model Armor Templates, and Azure AI Content Safety Policies.
---

# multicloud_ai_guardrail (Resource)

Unified AI Safety Guardrail supporting AWS Bedrock Guardrails, GCP Model Armor Templates, and Azure AI Content Safety Policies.

## Cloud Targets
- **AWS Target:** aws_bedrock_guardrail
- **GCP Target:** Model Armor Template
- **Azure Target:** Azure AI Content Safety Policy

## How It Works

The `multicloud_ai_guardrail` resource enforces PII redaction, prompt-injection shields, and blocked-topic content filters for generative AI endpoints across AWS Bedrock, GCP Model Armor, and Azure AI.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_ai_guardrail" "basic" {
  provider_type           = "aws"
  guardrail_name          = "enterprise-llm-safety"
  blocked_topics          = ["financial_advice", "medical_diagnosis"]
  pii_redaction_enabled   = true
  prompt_injection_shield = true
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_ai_guardrail" "gcp_advanced" {
  provider_type           = "gcp"
  guardrail_name          = "vertex-model-armor-prod"
  pii_redaction_enabled   = true
  prompt_injection_shield = true
  policy_json             = "{\"severity_threshold\":\"MEDIUM\"}"
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `guardrail_name` (String, Required) Guardrail identifier.
- `blocked_topics` (List[String], Optional) Denied topic categories.
- `pii_redaction_enabled` (Bool, Optional) Mask PII in prompts and outputs.
- `prompt_injection_shield` (Bool, Optional) Block prompt injection/jailbreak attempts.
- `policy_json` (String, Optional) Custom content filter threshold policy JSON.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
