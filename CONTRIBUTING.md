# Contributing to `terraform-provider-multicloud`

Thank you for your interest in contributing to `terraform-provider-multicloud`! This document outlines developer setup, testing procedures, resource generator usage, and pull request standards.

---

## 1. Local Development Setup

### Prerequisites
- **Go 1.26.12+** (pinned in `go.mod` and synced across all CI workflows via `go-version-file`)
- **Terraform CLI 1.8+**
- **Git**

### Clone & Build
```bash
# Clone repository
git clone https://github.com/abmarcum/multi-cloud-provider.git
cd multi-cloud-provider

# Build provider executable binary
go build -o terraform-provider-multicloud .
```

---

## 2. Running Unit, Security & Benchmark Tests

All pull requests must pass 100% of automated unit tests, race detection, `gosec`, and `govulncheck`:

```bash
# Execute unit & acceptance test suite with race detector
TF_ACC=1 go test -race -count=1 ./...

# Run static analysis, SAST (gosec), and vulnerability scanning (govulncheck)
go vet ./...
go run github.com/securego/gosec/v2/cmd/gosec@latest ./...
go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# Execute fuzz testing
go test -fuzz=FuzzSanitizeResourceName -fuzztime=10s ./internal/cloud/sanitizer/...

# Execute benchmark profiling
go test -bench=. -benchmem ./internal/cloud/sanitizer/...
```

---

## 3. Developer CLI Utilities

### 3.1 Terraform State Drift Detector (`tools/cmd/drift-detector`)
Scan Terraform state files (`.tfstate`) against live or mock cloud APIs to detect out-of-band drift:

```bash
go run ./tools/cmd/drift-detector --state terraform.tfstate
```

### 3.2 Resource Schema Validator (`tools/cmd/gen-resources`)
Validate all registered `multicloud_*` resource metadata and mandatory schema attributes (`id`, `region`, `extra_config`):

```bash
go run ./tools/cmd/gen-resources
```

### 3.3 Provider HCL & State Converter CLI (`tools/cmd/tf-migrate`)
Convert legacy AWS, GCP, and Azure HCL manifests into unified `multicloud_*` definitions and generate state migration scripts:

```bash
go run ./tools/cmd/tf-migrate --input-dir ./legacy_tf --out-file multicloud_migrated.tf --migrate-state
```

### 3.4 Interactive Terminal TUI (`tools/cmd/tui`)
Inspect local infrastructure schemas and cost estimates interactively:

```bash
go run ./tools/cmd/tui
```

---

## 4. Pull Request Standards

1. **Test Coverage:** Ensure new resources or functions include unit tests (`*_test.go`) passing `go test -race ./...`.
2. **Sensitive Attributes & Pre-Apply Forwarding:** Mark secrets, passwords, and tokens as `Sensitive: true` in resource schemas, and forward security-relevant fields (`encryption_enabled`, `cidr_block`, `environment_variables`, inline code/policies/definitions, `tags`) on both `Create` and `Update`.
3. **Hardened Outbound HTTP:** Use `internal/cloud/httpclient.NewHardened` and `httpclient.DrainAndClose` for all outbound HTTP requests to enforce TLS 1.2+, SSRF/redirect guards, and keep-alive connection pooling.
4. **Naming Sanitization:** Pass resource names through `sanitizer.SanitizeResourceName()` and cloud identifiers through `sanitizer.SanitizeCloudIdentifier()`.
5. **Security Checks & Docs:** Ensure `gosec ./...` and `govulncheck ./...` pass cleanly, update [docs/RESOURCES_REFERENCE.md](docs/RESOURCES_REFERENCE.md) (and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for subsystem changes), and run `go run ./tools/cmd/gen-docs`.
