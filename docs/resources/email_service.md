---
# subcategory: "Messaging"
page_title: "multicloud_email_service Resource - terraform-provider-multicloud"
description: |-
  Unified Transactional Email Service supporting AWS SES v2, GCP Email Relay, and Azure Communication Services Email.
---

# multicloud_email_service (Resource)

Unified Transactional Email Service supporting AWS SES v2, GCP Email Relay, and Azure Communication Services Email.

## Cloud Targets
- **AWS Target:** aws_sesv2_email_identity
- **GCP Target:** Email Relay / PubSub Bridge
- **Azure Target:** azurerm_email_communication_service

## How It Works

The `multicloud_email_service` resource configures verified sending domains, DKIM signing, and SPF-aligned MAIL FROM subdomains for transactional email delivery.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_email_service" "basic" {
  provider_type    = "aws"
  identity_name    = "transactional-mailer"
  domain_name      = "mail.example.com"
  dkim_enabled     = true
  mail_from_domain = "bounce.mail.example.com"
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_email_service" "azure_advanced" {
  provider_type = "azure"
  identity_name = "notifications-acs-email"
  domain_name   = "notify.example.com"
  dkim_enabled  = true
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `identity_name` (String, Required) Email identity identifier.
- `domain_name` (String, Required) Verified sending domain.
- `dkim_enabled` (Bool, Optional) Enable DKIM signing.
- `mail_from_domain` (String, Optional) Custom MAIL FROM subdomain.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
