# Architecture, Security & Performance (`v0.2.0`)

This document details the internal architecture, security hardening controls, concurrency design, and CI/CD pipelines powering `terraform-provider-multicloud`.

---

## 1. System Overview

`terraform-provider-multicloud` runs as an out-of-process gRPC plugin managed by the Terraform CLI using HashiCorp's `terraform-plugin-framework`. It maps **96 unified resources** (`multicloud_*`) and **10 unified data sources** to native **AWS**, **GCP**, and **Azure** APIs behind a shared pre-apply security, FinOps, and resiliency pipeline.

```mermaid
graph TD
    subgraph Terraform_Engine ["Terraform Engine"]
        TF_CLI["Terraform Core CLI"]
        TF_State["Terraform State (.tfstate)"]
    end

    subgraph Provider_Plugin ["terraform-provider-multicloud (v0.2.0)"]
        gRPC["gRPC Server Interface"]
        PF_Core["terraform-plugin-framework"]

        subgraph Core_Services ["Domain Subpackages (internal/cloud/)"]
            Config["Provider Config & ClientManager"]
            HTTP["cloud/httpclient - TLS 1.2+ & SSRF/Redirect Guards"]
            Adapters["cloud/adapters - CloudAdapter & Pre-Apply Gates"]
            Sanitizer["cloud/sanitizer - Name, Identifier & Control Sanitizer"]
            Security["cloud/security - Policy, CIS, OPA Rego, Secret Scanner, KMS"]
            Pricing["cloud/pricing - Live Pricing & Arm64 Cost Optimizer"]
            Telem["cloud/telemetry - OTLP Exporter, Bounded Cache, Worker Pool"]
            Resiliency["cloud/resiliency - Retry Middleware & Log Redaction"]
        end

        subgraph Registry_Layer ["Unified Schemas (internal/resources/)"]
            Resources["96 Unified Resources (multicloud_*)"]
            DataSources["10 Unified Data Sources"]
        end

        subgraph Cloud_Adapters ["Cloud Drivers (internal/cloud/adapters/)"]
            AWS_Adapter["AWS Adapter (SDK v2 + SigV4 REST)"]
            GCP_Adapter["GCP Adapter (OAuth2 + REST)"]
            Azure_Adapter["Azure Adapter (Entra Token Cache + ARM REST)"]
        end
    end

    subgraph Upstream_Clouds ["Target Cloud APIs"]
        AWS_API["AWS APIs"]
        GCP_API["GCP APIs"]
        Azure_API["Azure ARM APIs"]
    end

    TF_CLI <-->|gRPC| gRPC
    gRPC --> PF_Core
    PF_Core --> Config
    PF_Core --> Registry_Layer
    Registry_Layer --> Adapters
    Registry_Layer --> Pricing
    Registry_Layer --> Security
    Adapters --> Sanitizer
    Adapters --> Security
    Adapters --> Resiliency
    Adapters --> Telem
    Resiliency --> Cloud_Adapters
    Cloud_Adapters --> HTTP
    Pricing --> HTTP
    Telem --> HTTP
    HTTP --> AWS_API
    HTTP --> GCP_API
    HTTP --> Azure_API
```

---

## 2. Package Layout

```text
internal/
├── provider/
│   ├── provider.go            # Provider schema + registration of 96 resources & 10 data sources
│   ├── models.go              # Provider configuration models
│   └── client_manager.go      # Thread-safe lazy SDK config initialization & isolated default tags
├── resources/
│   ├── common_lifecycle.go    # Shared CRUD lifecycle helpers, extra_config filtering, region resolution
│   ├── resource_*.go          # 96 unified multi-cloud resource definitions
│   └── datasource_*.go        # 10 unified multi-cloud data source definitions
└── cloud/
    ├── httpclient/            # Leaf package: hardened TLS 1.2+ client, SSRF/redirect guards, DrainAndClose
    ├── adapters/
    │   ├── adapter_interface.go # CloudAdapter facade & pre-apply policy/OPA/secret gates
    │   ├── common/              # Shared request/response types & reserved-key guards
    │   ├── aws/                 # AWS SDK v2 (cached S3 client) & SigV4 REST driver
    │   ├── gcp/                 # GCP REST driver & long-lived cached OAuth2 TokenSource
    │   └── azure/               # Azure ARM driver & secret-bound OAuth2 token cache
    ├── pricing/               # Live Azure/AWS/GCP pricing (bounded TTL cache) & Arm64 optimizer
    ├── resiliency/            # Exponential backoff (lock-free jitter) & error redaction
    ├── sanitizer/             # Cloud-specific name, identifier & terminal control/bidi sanitizers
    ├── security/              # Policy engine, CIS auditor, OPA Rego engine, secret scanner, KMS verifier
    └── telemetry/             # OTLP HTTP exporter, ring buffer, bounded cache, fixed worker pool
```

---

## 3. Security Architecture & Transport Hardening

- **Hardened Outbound HTTP (`internal/cloud/httpclient`)**:
  - All outbound requests (AWS/GCP/Azure adapters, OTLP telemetry, live pricing feeds) share a TLS 1.2+ pooled transport (`MaxIdleConns=100`, `MaxIdleConnsPerHost=32`).
  - `IsSafeOutboundURL` parses URLs via `net/netip.ParseAddr`, rejects URL userinfo (`@`), blocks link-local IPv4/IPv6 (`169.254.0.0/16`, `fe80::/10`), IPv4-mapped IPv6 (`::ffff:169.254.169.254`), cloud metadata endpoints (`fd00:ec2::254`, `100.100.100.200`, `metadata.google.internal`, `metadata.goog`, trailing-dot FQDNs), and unspecified addresses (`0.0.0.0`, `::`).
  - `CheckRedirect` validates every redirect target against `IsSafeOutboundURL`, caps redirects at 5, and strips `Authorization`, `X-Api-Key`, and `X-Goog-Api-Key` headers when redirects cross scheme or host boundaries.
- **Pre-Apply Policy & OPA Isolation (`internal/cloud/security`, `adapter_interface.go`)**:
  - Enforced consistently on both `Create` and `Update` lifecycles.
  - Built-in policy rules enforce encryption-at-rest (`storage_bucket`, `block_volume`, `shared_filesystem`, `backup_vault`, `audit_trail`, `vm_image`, `graph_database`, `timeseries_db`, `data_catalog`, `model_registry`), block public storage/databases (`storage_bucket`, `db_instance`, `db_read_replica`), enforce KMS key rotation, and validate IPv4/IPv6 `cidr_block` notation (`virtual_network`, `subnet`).
  - Provider credentials and internal keys (`aws_*`, `gcp_credentials`, `azure_*`, `_client_manager`, `mock_mode`) are stripped before OPA Rego input construction and blocked from override via `extra_config`.
  - `OPA_POLICY_PATH` enforces regular-file checks and a `1 MiB` file size cap, caching file mtimes and compiled Rego rule ASTs.
- **Recursive Pre-Apply Secret Scanning (`secret_scanner.go`)**:
  - Scans top-level attributes, inline code/policies (`user_data`, `code_content`, `config_value`, `definition`, `assume_role_policy`, `policy_json`, `policy_document`, `schema_definition`, `script_content`, `payload`, `condition_expression`, `endpoint`), and nested maps/slices (`environment_variables`, `tags`, `labels`, `extra_config`).
  - Detects AWS access/secret keys (`=` and JSON/YAML `:`), RSA/EC/DSA/OpenSSH/PKCS#8 private keys, GCP service account JSONs & API keys (`AIza...`), Azure Storage `AccountKey`s, JWTs, GitHub PATs (`ghp_`, `github_pat_`), and Slack tokens (`xox[baprs]-`).
- **Authentication & Query Hardening**:
  - Azure bearer token cache keys bind to `SHA-256(client_secret)` (`tenantID:clientID:hash`) so rotated or invalid secrets cannot hit stale cached tokens.
  - GCP `token_uri` values are strictly parsed via `url.Parse` (rejecting userinfo smuggling); credential files enforce regular-file and `1 MiB` limits and surface explicit read errors.
  - Azure Retail Prices SKU filters are strictly validated against OData injection (`isValidAzureSKUName`); GCP Billing API keys are sent via `X-Goog-Api-Key` headers rather than URL query parameters.
- **Path-Traversal, Terminal & Log Sanitization**:
  - `SanitizeResourceName` strips `..`, `/`, and `\` both before and after ASCII filtering, preventing filter-order `..` re-introduction (verified via `FuzzSanitizeResourceName`).
  - `StripControlChars` removes ASCII control bytes, C1 control characters (`U+0080`–`U+009F`), and Unicode bidirectional overrides (`U+202A`–`U+202E`, `U+2066`–`U+2069`).
  - `RedactSensitiveLogInfo` redacts bearer tokens, AWS SigV4 signatures, AWS access key IDs, GitHub PATs, PEM blocks, and secret parameters while preserving `errors.Is` sentinel matching (such as `ErrNotFound`).

---

## 4. Performance & Concurrency Design

- **HTTP Keep-Alive Connection Reuse**: Every adapter, pricing, and OTLP response drains a bounded remainder (up to `64 KiB`) via `httpclient.DrainAndClose` before closing, preventing TCP/TLS socket tear-down.
- **Long-Lived Client & Credential Reuse**:
  - AWS caches `(aws.Config, *s3.Client)` per credential hash and region using the shared hardened HTTP client.
  - GCP caches `oauth2.TokenSource` instances bound to `context.Background()` + hardened HTTP client so refreshes survive individual request cancellations.
  - `ClientManager.GetAWSConfig` and GCP default token initialization use mutex-guarded lazy init (avoiding `sync.Once` permanent failure latching), isolate `default_tags` copies per request, and provide a zero-allocation `DefaultRegion` fast path.
- **Bounded Memory Caches**:
  - `CacheEngine` caps entries at `4096` with expired sweeps and batched headroom eviction (`128`), eliminating unbounded growth and O(N²) write-lock scans.
  - `priceCache` (`512` cap) and `azureTokenCache` (`256` cap) enforce bounded capacities with expired-entry eviction.
- **Low-Overhead Concurrency & Retry**:
  - `ConcurrentEvaluator` uses a fixed `maxWorkers` pool consuming tasks via `atomic.Int64` instead of spawning one goroutine per task.
  - `ExecuteWithRetry` uses lock-free `math/rand/v2` jitter and skips backoff sleep after the final failed attempt.

---

## 5. CI/CD & Quality Gates (`.github/workflows/`)

All workflows pin the Go toolchain from `go.mod` (`go 1.26.12`) via `go-version-file: 'go.mod'`:

| Workflow | Purpose |
| :--- | :--- |
| `security.yml` | Runs `gosec ./...` (SAST) and `govulncheck ./...` (dependency & stdlib CVE scan) |
| `provider-ci.yml` | Cross-platform build (`ubuntu`, `macos`, `windows`), `go test -race ./...`, and sanitizer fuzzing |
| `acceptance-tests.yml` | Runs `TF_ACC=1 go test -v ./internal/resources/...` |
| `quality-gate.yml` | Runs `go vet ./...`, statement coverage profile, and `tools/cmd/gen-coverage` |
| `schema-doc-sync.yml` | Verifies `docs/resources/` matches `tools/cmd/gen-docs` output |
| `api-sync.yml` | Monthly upstream AWS/GCP/Azure SDK dependency sync & automated PR |
| `release.yml` | Tag-triggered (`v*`) GoReleaser cross-compilation, `SHA256SUMS`, GPG signing, and GitHub Release publishing |
