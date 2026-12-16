package security

import (
	"fmt"
	"net"
	"strings"
)

// PolicyViolation represents an architectural policy evaluation failure
type PolicyViolation struct {
	RuleName     string
	ResourceName string
	Severity     string
	Message      string
}

// ValidatePolicy evaluates unified resource attributes against organizational security guidelines
func ValidatePolicy(resourceType string, resourceName string, attributes map[string]interface{}) []PolicyViolation {
	var violations []PolicyViolation
	if attributes == nil {
		return violations
	}

	// Rule 1: Storage and backup resources must not be public and must not explicitly disable encryption
	if strings.Contains(resourceType, "storage_bucket") {
		if public, ok := attributes["is_public"].(bool); ok && public {
			violations = append(violations, PolicyViolation{
				RuleName:     "NO_PUBLIC_STORAGE",
				ResourceName: resourceName,
				Severity:     "CRITICAL",
				Message:      fmt.Sprintf("Resource '%s' violates security policy: Storage buckets cannot be publicly accessible.", resourceName),
			})
		}
	}
	if strings.Contains(resourceType, "storage_bucket") ||
		strings.Contains(resourceType, "block_volume") ||
		strings.Contains(resourceType, "shared_filesystem") ||
		strings.Contains(resourceType, "backup_vault") ||
		strings.Contains(resourceType, "audit_trail") ||
		strings.Contains(resourceType, "vm_image") ||
		strings.Contains(resourceType, "graph_database") ||
		strings.Contains(resourceType, "timeseries_db") ||
		strings.Contains(resourceType, "data_catalog") ||
		strings.Contains(resourceType, "model_registry") {
		if enc, ok := attributes["encryption_enabled"].(bool); ok && !enc {
			violations = append(violations, PolicyViolation{
				RuleName:     "STORAGE_ENCRYPTION_REQUIRED",
				ResourceName: resourceName,
				Severity:     "HIGH",
				Message:      fmt.Sprintf("Resource '%s' violates security policy: Storage, database, and backup resources must enable encryption at rest.", resourceName),
			})
		}
	}

	// Rule 2: Relational databases and read replicas cannot be publicly accessible
	if strings.Contains(resourceType, "db_instance") || strings.Contains(resourceType, "db_read_replica") {
		if public, ok := attributes["publicly_accessible"].(bool); ok && public {
			violations = append(violations, PolicyViolation{
				RuleName:     "DB_PUBLIC_ACCESS_DISALLOWED",
				ResourceName: resourceName,
				Severity:     "CRITICAL",
				Message:      fmt.Sprintf("Resource '%s' violates security policy: Database instances cannot be publicly accessible.", resourceName),
			})
		}
	}

	// Rule 3: KMS keys must not explicitly disable key rotation
	if strings.Contains(resourceType, "kms_key") {
		rotDisabled := false
		if enabled, ok := attributes["rotation_enabled"].(bool); ok && !enabled {
			rotDisabled = true
		}
		if enabled, ok := attributes["enable_key_rotation"].(bool); ok && !enabled {
			rotDisabled = true
		}
		if rotDisabled {
			violations = append(violations, PolicyViolation{
				RuleName:     "KMS_ROTATION_REQUIRED",
				ResourceName: resourceName,
				Severity:     "HIGH",
				Message:      fmt.Sprintf("Resource '%s' violates security policy: KMS keys must have automatic key rotation enabled.", resourceName),
			})
		}
	}

	// Rule 4: Network CIDR blocks must be valid IPv4/IPv6 CIDR notation
	if cidr, ok := attributes["cidr_block"].(string); ok && strings.TrimSpace(cidr) != "" {
		if _, _, err := net.ParseCIDR(strings.TrimSpace(cidr)); err != nil {
			violations = append(violations, PolicyViolation{
				RuleName:     "INVALID_CIDR_BLOCK",
				ResourceName: resourceName,
				Severity:     "HIGH",
				Message:      fmt.Sprintf("Resource '%s' has an invalid cidr_block '%s'.", resourceName, cidr),
			})
		}
	}

	return violations
}
