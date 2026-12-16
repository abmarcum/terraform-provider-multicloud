# Multi-Cloud Terraform Provider (`terraform-provider-multicloud`)

[![Terraform Provider](https://img.shields.io/badge/Terraform-Plugin%20Framework-purple.svg)](https://developer.hashicorp.com/terraform/plugin/framework)
[![Go Version](https://img.shields.io/badge/Go-1.26.12+-blue.svg)](https://golang.org)
[![Tests Status](https://img.shields.io/badge/Tests-100%25%20PASSING-brightgreen.svg)](#building-and-testing)
[![Cloud Support](https://img.shields.io/badge/Clouds-AWS%20|%20GCP%20|%20Azure-orange.svg)](#complete-resource-mapping-matrix)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
![AI Generated](https://img.shields.io/badge/Google-Gemini-yellow.svg)

A custom Terraform Provider written by Gemini 3.6 Flash in Go using HashiCorp's `terraform-plugin-framework` that allows platform engineering teams to provision and manage cloud infrastructure across **AWS**, **GCP**, and **Azure** using a **single, unified set of HCL resource definitions**.

---

## Executive Summary

Managing multi-cloud infrastructure traditionally requires writing and maintaining separate Terraform manifests for each cloud provider (`aws_s3_bucket`, `google_storage_bucket`, `azurerm_storage_container`). 

`terraform-provider-multicloud` abstracts cloud-specific SDK primitives behind **96 unified resources** (`multicloud_*`) and **10 data sources**. A single resource definition can deploy to AWS, GCP, or Azure by setting `provider_type = "aws" | "gcp" | "azure"`, while handling cross-cloud naming constraints, retries, security auditing, cost optimization, OPA Rego compliance, secret scanning, and failover policies automatically under the hood.

---

## Documentation Quick Links

- [User Guide & Operations Runbook](docs/USER_GUIDE.md)
- [Unified Resource Reference Manual (96 Resources & 10 Data Sources)](docs/RESOURCES_REFERENCE.md)
- [Open-Source Contributor Guidelines](CONTRIBUTING.md)
- [Terraform Registry Resource Docs Index](docs/resources/)
- [Terraform Registry Data Source Docs Index](docs/data-sources/)

---

## Key Enterprise Features

- **96 Unified Resources & 10 Data Sources:** Standardized HCL schemas for storage, compute, Kubernetes node pools, GPU/Spot fleets, networking, hybrid interconnects, databases, governance/IAM, security, analytics/AI guardrails, observability, messaging, backup plans, and GreenOps/FinOps data sources.
- **Intel Xeon Default Hardware & Explicit `instance_type` SKUs:** Compute resources default to Intel Xeon Platinum hardware (`m6i.*` on AWS, `n2-standard-*` on GCP, `Standard_D*s_v5` on Azure). Customers can either rely on abstract size tiers (`small`, `medium`, `large`) or specify exact cloud instance SKUs directly via `instance_type = "m6i.xlarge"`.
- **Production Live API Execution & Opt-In Mocking (`mock_mode`):** `terraform plan` and `terraform apply` execute live API calls against AWS, GCP, and Azure by default (`mock_mode = false`), returning authentic cloud diagnostics when credentials or calls fail. An explicit opt-in (`mock_mode = true` or `MULTICLOUD_MOCK_MODE=true`) allows offline dry-run testing and CI/CD simulation.
- **Cloud-Specific Pass-Through (`extra_config`):** Optional escape-hatch map attribute across all 96 resources enabling engineers to pass provider-specific properties (`aws_s3_bucket_key_enabled`, `gcp_storage_class`, `azure_enable_ddos_protection`) directly to underlying cloud SDKs.
- **HCL & State Migration Converter (`tools/cmd/tf-migrate`):** Automated migration tool converting legacy AWS (`aws_*`), GCP (`google_*`), and Azure (`azurerm_*`) `.tf` files into unified `multicloud_*` HCL manifests, extracting `extra_config` properties and generating `terraform state mv` scripts to preserve active cloud state without infrastructure destruction.
- **100% Test Suite Package Coverage:** Every package in the repository (`internal/cloud/*`, `internal/provider`, `internal/resources`, `tools/cmd/*`) contains unit test suites verified with `go test -v ./...`.
- **Modularized Domain Subpackages (`internal/cloud/`):** Clean separation of concerns into domain subpackages:
  - `internal/cloud/httpclient`: Shared hardened HTTP client (TLS 1.2+, SSRF-safe URL & redirect validation, cross-host auth header stripping, and bounded keep-alive body draining).
  - `internal/cloud/resiliency`: Exponential backoff with lock-free jitter (`math/rand/v2`), context timeouts, and sensitive error redaction preserving `errors.Is` sentinel matching.
  - `internal/cloud/security`: CIS security auditor, OPA Rego engine (with cached file/AST compilation and credential-filtered input), recursive credential leak scanner, policy validator, and KMS verifier.
  - `internal/cloud/pricing`: Pre-apply monthly cost estimator with live API feeds (bounded TTL cache, OData SKU validation, header-based GCP API key auth) and Arm64 cost optimizer.
  - `internal/cloud/telemetry`: OpenTelemetry OTLP exporter (ring buffer + SSRF-safe transport), bounded TTL cache engine, and fixed worker-pool concurrent evaluator.
  - `internal/cloud/sanitizer`: Cloud-agnostic resource name sanitizer, URL identifier sanitizer, and ASCII/C1/bidi control character stripper.
  - `internal/cloud/adapters`: Unified `CloudAdapter` interface, pre-apply enforcement pipeline, and AWS/GCP/Azure drivers.
- **Native Go Fuzz Testing Suite (`sanitizer_fuzz_test.go`):** Native Go fuzz testing (`FuzzSanitizeResourceName`, `FuzzScanForSecretLeaks`) verifying non-empty output and path-traversal invariants (`..`, `/`, `\`).
- **Performance Profiling Benchmarks (`performance_bench_test.go`):** Benchmark suite (`go test -bench=.`) measuring execution latency (`ns/op`) and heap allocations across sanitization, price lookups, and memoization caches.
- **Code Coverage Quality Gate Exporter (`tools/cmd/gen-coverage`):** Exporter tool compiling code coverage dashboards and verifying the coverage quality gate.
- **Pre-Apply Credential & Secret Leak Scanner (`secret_scanner.go`):** Built-in scanner detecting AWS access/secret keys (`=` and JSON/YAML `:`), RSA/EC/DSA/OpenSSH/PKCS#8 private keys, GCP service account JSONs & API keys, Azure Storage `AccountKey`s, JWTs, GitHub PATs, and Slack tokens recursively across nested maps/slices (`environment_variables`, `tags`, `extra_config`) and inline code/policy attributes on both `Create` and `Update`.
- **KMS Customer-Managed Key (CMK) Compliance Verifier (`kms_verifier.go`):** Verifies customer-managed KMS key usage and 90-day automated key rotation settings across AWS KMS, GCP KMS, and Azure Key Vault.
- **Automated SAST & Vulnerability Scan Workflow (`.github/workflows/security.yml`):** Runs `gosec` static code security analysis and `govulncheck` dependency vulnerability checks in GitHub Actions CI.
- **Supply Chain Security & SBOM Generator (`tools/cmd/gen-sbom`):** Exports SPDX / CycloneDX formatted Software Bill of Materials (SBOM) JSON to satisfy FedRAMP and SOC 2 supply chain auditing requirements.
- **Terraform Registry Release Pipeline (`.github/workflows/release.yml`):** Automated GoReleaser matrix build cross-compiling for Linux, macOS, and Windows with GPG binary signing.
- **Open Policy Agent (OPA) Custom Rego Policy Engine (`opa_engine.go`):** Evaluates multi-cloud manifests against custom `.rego` compliance policy files (`OPA_POLICY_PATH`) pre-apply during `terraform plan`.
- **Infrastructure Drift Detector CLI (`tools/cmd/drift-detector`):** Continuous drift detection utility comparing live active infrastructure state against `.tfstate`.
- **Backstage & Kratix IDP Exporter (`tools/cmd/gen-kratix`):** Exports unified resource definitions into Kratix Promises and Backstage Software Catalog templates.
- **Interactive Terminal TUI Inspector (`tools/cmd/tui`):** Command-line TUI application for live infrastructure inspection, cost analysis, and drift visualization.

---

## Cloud Authentication & Environment Setup

`terraform-provider-multicloud` supports credentials supplied via HCL attributes or environment variables across GCP, AWS, and Azure.

### 1. Google Cloud Platform (GCP)
- **Application Default Credentials (ADC)**:
  ```bash
  gcloud auth application-default login
  export GCP_PROJECT="your-gcp-project-id"
  ```

### 2. Amazon Web Services (AWS)
- **Environment Variables**:
  ```bash
  export AWS_REGION="us-west-2"
  export AWS_ACCESS_KEY_ID="AKIA..."
  export AWS_SECRET_ACCESS_KEY="wJalr..."
  export AWS_ACCOUNT_ID="123456789012"
  ```

### 3. Microsoft Azure
- **ARM Service Principal / Bearer Authentication**:
  ```bash
  export AZURE_SUBSCRIPTION_ID="00000000-0000-0000-0000-000000000000"
  export AZURE_TENANT_ID="00000000-0000-0000-0000-000000000000"
  export AZURE_CLIENT_ID="00000000-0000-0000-0000-000000000000"
  export AZURE_CLIENT_SECRET="your-client-secret"
  ```

---

## Security Architecture & Transport Hardening

- **Hardened HTTP Transport & SSRF Defense (`internal/cloud/httpclient`)**: All outbound calls (cloud adapters, OTLP telemetry, and live pricing APIs) share a TLS 1.2+ pooled transport with `CheckRedirect` enforcement, cross-host sensitive header stripping (`Authorization`, `X-Api-Key`, `X-Goog-Api-Key`), bounded keep-alive response body draining (`DrainAndClose`), and `netip`-based SSRF blocking (link-local IPv4/IPv6, IPv4-mapped IPv6, cloud metadata endpoints, unspecified IPs, and URL userinfo smuggling).
- **Pre-Apply Policy & OPA Isolation**: Built-in policies enforce encryption-at-rest (`storage_bucket`, `block_volume`, `shared_filesystem`, `backup_vault`), block public storage/databases, enforce KMS rotation, and validate CIDR blocks (`virtual_network`, `subnet`) on both `Create` and `Update`. Provider credentials and internal keys are stripped before OPA Rego evaluation, and `OPA_POLICY_PATH` enforces regular-file and 1 MiB size bounds.
- **Credential & Auth Hardening**: Azure OAuth token cache keys bind to `SHA-256(client_secret)` with bounded eviction; GCP service account `token_uri` values are strictly parsed via `url.Parse` and cached token sources run on long-lived contexts; AWS SDK clients reuse cached `*s3.Client` instances with the hardened HTTP client; GCP Billing API keys are transmitted via `X-Goog-Api-Key` headers instead of URL query strings.
- **REST Parameter, Path & Terminal Sanitization**: Resource names and cloud identifiers are escaped via `url.PathEscape`/`url.QueryEscape` and stripped of path-traversal sequences (`..`, `/`, `\`) before and after character filtering; CLI/TUI output strips ASCII/C1 control characters and Unicode bidirectional override runes (`StripControlChars`); Azure pricing SKU queries are validated against OData filter injection.
- **Sanitized Diagnostics with Sentinel Preservation**: HTTP error bodies and retried errors redact bearer tokens, AWS SigV4 signatures, AWS access key IDs, GitHub PATs, PEM private keys, and secret parameters while preserving `errors.Is` sentinel matching (such as `ErrNotFound`).

---

## System Architecture

The provider executes as an out-of-process gRPC plugin managed by the Terraform CLI. It translates unified Terraform state operations into native cloud API calls via modular driver subpackages under `internal/cloud/adapters/`:

```text
internal/cloud/
├── httpclient/             # Shared TLS 1.2+ HTTP client, SSRF/redirect guards, body draining
├── adapters/
│   ├── adapter_interface.go # Facade interface, pre-apply policy/OPA/secret gates & dispatchers
│   ├── common/              # Shared models, credential key guards & transport delegates
│   ├── gcp/                 # GCP REST API driver & cached OAuth2 TokenSource
│   ├── aws/                 # AWS SDK v2 (cached S3 client) & SigV4 REST driver
│   └── azure/               # Azure ARM REST driver & secret-bound token cache
├── pricing/                 # Live pricing feeds (bounded TTL cache) & Arm64 optimizer
├── resiliency/              # Retry middleware (lock-free jitter) & log redaction
├── sanitizer/               # Name, identifier & terminal control/bidi sanitizers
├── security/                # CIS auditor, OPA Rego engine, secret scanner & KMS verifier
└── telemetry/               # OTLP exporter, bounded cache engine & worker-pool evaluator
```

```mermaid
graph TD
    subgraph Terraform_Engine ["Terraform Engine"]
        TF_CLI["Terraform Core CLI"]
        TF_State["Terraform State Manager .tfstate"]
    end

    subgraph Provider_Plugin ["terraform-provider-multicloud Plugin"]
        gRPC["gRPC Server Interface"]
        PF_Core["terraform-plugin-framework"]

        subgraph Core_Services ["Modularized Provider Subsystems (internal/cloud/)"]
            Config["Provider Config & Auth Resolver"]
            CM["Cloud Client Manager"]
            Adapters["cloud/adapters - CloudAdapter Interface"]
            Sanitizer["cloud/sanitizer - Name Sanitizer"]
            Security["cloud/security - CIS Auditor & OPA Rego"]
            Pricing["cloud/pricing - Live Price & Cost Optimizer"]
            Telem["cloud/telemetry - OpenTelemetry & Cache"]
            Resiliency["cloud/resiliency - Retry Middleware"]
        end

        subgraph Resource_Layer ["Unified Resource Registry"]
            R_Bucket["multicloud_storage_bucket"]
            R_VM["multicloud_virtual_machine"]
            R_DataSync["multicloud_data_sync"]
            R_Identity["multicloud_identity_federation"]
            R_Other["92 Other Unified Resources"]
        end

        subgraph Cloud_Adapters ["Cloud Adapters"]
            AWS_Adapter["AWS SDK Adapter"]
            GCP_Adapter["GCP SDK Adapter"]
            Azure_Adapter["Azure ARM SDK Adapter"]
        end
    end

    subgraph Upstream_Clouds ["Target Cloud APIs"]
        AWS_API["AWS Cloud APIs"]
        GCP_API["GCP Cloud APIs"]
        Azure_API["Azure ARM APIs"]
    end

    TF_CLI <-->|gRPC Protocol| gRPC
    gRPC --> PF_Core
    PF_Core --> Config
    Config --> CM
    CM --> Adapters

    PF_Core --> Resource_Layer
    Resource_Layer --> Sanitizer
    Resource_Layer --> Security
    Resource_Layer --> Pricing
    Resource_Layer --> Telem
    Resource_Layer --> Resiliency

    Resiliency --> Cloud_Adapters

    AWS_Adapter -->|aws-sdk-go-v2| AWS_API
    GCP_Adapter -->|cloud.google.com/go| GCP_API
    Azure_Adapter -->|azure-sdk-for-go| Azure_API
```

---

## Complete Resource Mapping Matrix (96 Resources)

| Category | Unified Resource (`multicloud_*`) | AWS Target (`hashicorp/aws`) | GCP Target (`hashicorp/google`) | Azure Target (`hashicorp/azurerm`) |
| :--- | :--- | :--- | :--- | :--- |
| **Analytics**| [`multicloud_ai_endpoint`](docs/resources/ai_endpoint.md) | `aws_sagemaker_endpoint` | `google_vertex_ai_endpoint` | `azurerm_cognitive_account` |
| **Analytics**| [`multicloud_ai_guardrail`](docs/resources/ai_guardrail.md) | `aws_bedrock_guardrail` | Model Armor Template | Azure AI Content Safety Policy |
| **Analytics**| [`multicloud_data_catalog`](docs/resources/data_catalog.md) | `aws_glue_catalog_database` | `google_dataplex_lake` | `azurerm_purview_account` |
| **Analytics**| [`multicloud_data_pipeline`](docs/resources/data_pipeline.md) | `aws_glue_crawler` | `google_dataflow_job` | `azurerm_data_factory_pipeline` |
| **Analytics**| [`multicloud_data_warehouse`](docs/resources/data_warehouse.md) | `aws_redshift_cluster` | `google_bigquery_dataset` | `azurerm_synapse_workspace` |
| **Analytics**| [`multicloud_feature_store`](docs/resources/feature_store.md) | `aws_sagemaker_feature_group` | `google_vertex_ai_featurestore` | `azurerm_machine_learning_workspace` |
| **Analytics**| [`multicloud_model_registry`](docs/resources/model_registry.md) | `aws_sagemaker_model_package_group` | Vertex AI Model Registry | Azure ML Registry |
| **Analytics**| [`multicloud_search_index`](docs/resources/search_index.md) | `aws_opensearch_domain` | `google_discovery_engine_search_engine` | `azurerm_search_service` |
| **Analytics**| [`multicloud_vector_index`](docs/resources/vector_index.md) | `aws_opensearchserverless_collection` | `google_vertex_ai_index` | `azurerm_search_service` |
| **Compute** | [`multicloud_auto_scaling_group`](docs/resources/auto_scaling_group.md)| `aws_autoscaling_group` | `google_compute_instance_group_manager` | `azurerm_linux_virtual_machine_scale_set` |
| **Compute** | [`multicloud_batch_compute`](docs/resources/batch_compute.md)| `aws_batch_compute_environment` | `google_batch_job` | `azurerm_batch_pool` |
| **Compute** | [`multicloud_container_app`](docs/resources/container_app.md)| `aws_apprunner_service` | `google_cloud_run_v2_service` | `azurerm_container_app` |
| **Compute** | [`multicloud_cron_job`](docs/resources/cron_job.md)| `aws_scheduler_schedule` | `google_cloud_scheduler_job` | `azurerm_container_app_job` |
| **Compute** | [`multicloud_custom_machine_type`](docs/resources/custom_machine_type.md)| `aws_launch_template` | `google_compute_instance` | `azurerm_linux_virtual_machine` |
| **Compute** | [`multicloud_edge_function`](docs/resources/edge_function.md) | `aws_cloudfront_function` | `google_cloudfunctions_function` | `azurerm_frontdoor_rules_engine` |
| **Compute** | [`multicloud_gpu_cluster`](docs/resources/gpu_cluster.md) | EC2 Capacity Block / Batch | Vertex AI / GKE GPU Pool | Azure ND-Series VMSS |
| **Compute** | [`multicloud_serverless_function`](docs/resources/serverless_function.md)| `aws_lambda_function` | `google_cloudfunctions2_function` | `azurerm_linux_function_app` |
| **Compute** | [`multicloud_spot_pool`](docs/resources/spot_pool.md) | `aws_ec2_fleet` (Spot) | Spot Managed Instance Group | Spot VM Scale Set |
| **Compute** | [`multicloud_virtual_machine`](docs/resources/virtual_machine.md) | `aws_instance` | `google_compute_instance` | `azurerm_linux_virtual_machine` |
| **Compute** | [`multicloud_vm_image`](docs/resources/vm_image.md) | `aws_ami` | `google_compute_image` | `azurerm_shared_image` |
| **Compute** | [`multicloud_workflow`](docs/resources/workflow.md) | `aws_sfn_state_machine` | `google_workflows_workflow` | `azurerm_logic_app_workflow` |
| **Container**| [`multicloud_container_registry`](docs/resources/container_registry.md)| `aws_ecr_repository` | `google_artifact_registry_repository` | `azurerm_container_registry` |
| **Container**| [`multicloud_kubernetes_cluster`](docs/resources/kubernetes_cluster.md)| `aws_eks_cluster` | `google_container_cluster` | `azurerm_kubernetes_cluster` |
| **Container**| [`multicloud_kubernetes_node_pool`](docs/resources/kubernetes_node_pool.md)| `aws_eks_node_group` | `google_container_node_pool` | `azurerm_kubernetes_cluster_node_pool` |
| **Data Replication**| [`multicloud_data_sync`](docs/resources/data_sync.md) | S3 Cross-Region Replication | Storage Transfer Service | Azure Storage Sync Service |
| **Database** | [`multicloud_cache_cluster`](docs/resources/cache_cluster.md) | `aws_elasticache_cluster` | `google_redis_instance` | `azurerm_redis_cache` |
| **Database** | [`multicloud_db_instance`](docs/resources/db_instance.md) | `aws_db_instance` | `google_sql_database_instance` | `azurerm_postgresql_server` |
| **Database** | [`multicloud_db_read_replica`](docs/resources/db_read_replica.md) | `aws_db_instance` (Replica) | `google_sql_database_instance` (Replica) | PostgreSQL/MySQL Flexible Server Replica |
| **Database** | [`multicloud_graph_database`](docs/resources/graph_database.md) | `aws_neptune_cluster` | Spanner Graph | Cosmos DB Gremlin API |
| **Database** | [`multicloud_nosql_table`](docs/resources/nosql_table.md) | `aws_dynamodb_table` | `google_firestore_database` | `azurerm_cosmosdb_account` |
| **Database** | [`multicloud_timeseries_db`](docs/resources/timeseries_db.md) | `aws_timestreamwrite_database` | Bigtable Time-Series | `azurerm_kusto_cluster` |
| **Disaster Recovery**| [`multicloud_backup_plan`](docs/resources/backup_plan.md) | `aws_backup_plan` | `google_backup_dr_backup_plan` | `azurerm_data_protection_backup_policy` |
| **Disaster Recovery**| [`multicloud_backup_vault`](docs/resources/backup_vault.md) | `aws_backup_vault` | `google_backup_dr_backup_vault` | `azurerm_data_protection_backup_vault` |
| **Disaster Recovery**| [`multicloud_failover_policy`](docs/resources/failover_policy.md) | Route53 Failover Routing | Cloud DNS Failover Policy | Azure Traffic Manager / Front Door |
| **DNS** | [`multicloud_dns_health_check`](docs/resources/dns_health_check.md) | `aws_route53_health_check` | `google_monitoring_uptime_check_config` | `azurerm_traffic_manager_endpoint` |
| **DNS** | [`multicloud_dns_record`](docs/resources/dns_record.md) | `aws_route53_record` | `google_dns_record_set` | `azurerm_dns_a_record` |
| **DNS** | [`multicloud_dns_resolver`](docs/resources/dns_resolver.md) | `aws_route53_resolver_endpoint` | `google_dns_policy` | `azurerm_private_dns_resolver` |
| **DNS** | [`multicloud_dns_zone`](docs/resources/dns_zone.md) | `aws_route53_zone` | `google_dns_managed_zone` | `azurerm_dns_zone` |
| **DNS** | [`multicloud_dns_zone_link`](docs/resources/dns_zone_link.md) | `aws_route53_zone_association` | `google_dns_managed_zone` | `azurerm_private_dns_zone_virtual_network_link` |
| **DNS** | [`multicloud_dnssec`](docs/resources/dnssec.md) | `aws_route53_key_signing_key` | `google_dns_managed_zone` | `azurerm_dns_zone` |
| **FinOps** | [`multicloud_budget_alert`](docs/resources/budget_alert.md) | `aws_budgets_budget` | `google_billing_budget` | `azurerm_consumption_budget_subscription` |
| **IAM & Identity** | [`multicloud_iam_policy_binding`](docs/resources/iam_policy_binding.md) | `aws_iam_role_policy_attachment` | `google_project_iam_member` | `azurerm_role_assignment` |
| **IAM & Identity** | [`multicloud_iam_role`](docs/resources/iam_role.md) | `aws_iam_role` | `google_service_account` | `azurerm_user_assigned_identity` |
| **IAM & Identity** | [`multicloud_identity_federation`](docs/resources/identity_federation.md) | AWS IAM OIDC Provider | GCP Workload Identity | Azure Entra ID Workload Identity |
| **IAM & Identity** | [`multicloud_org_policy`](docs/resources/org_policy.md) | `aws_organizations_policy` (SCP) | `google_org_policy_policy` | `azurerm_policy_assignment` |
| **IAM & Identity** | [`multicloud_workload_identity_pool`](docs/resources/workload_identity_pool.md) | AWS IAM OIDC Provider | GCP Workload Identity Pool | Azure Entra Federated Credential |
| **Messaging**| [`multicloud_email_service`](docs/resources/email_service.md) | `aws_sesv2_email_identity` | Email Relay / PubSub Bridge | `azurerm_email_communication_service` |
| **Messaging**| [`multicloud_event_bridge`](docs/resources/event_bridge.md) | `aws_cloudwatch_event_bus` | `google_eventarc_trigger` | `azurerm_eventgrid_system_topic` |
| **Messaging**| [`multicloud_message_queue`](docs/resources/message_queue.md) | `aws_sqs_queue` | `google_pubsub_subscription` | `azurerm_servicebus_queue` |
| **Messaging**| [`multicloud_pubsub_topic`](docs/resources/pubsub_topic.md) | `aws_sns_topic` | `google_pubsub_topic` | `azurerm_servicebus_topic` |
| **Messaging**| [`multicloud_streaming_cluster`](docs/resources/streaming_cluster.md)| `aws_msk_cluster` | `google_managed_kafka_cluster` | `azurerm_eventhub_namespace` |
| **Networking**| [`multicloud_api_gateway`](docs/resources/api_gateway.md) | `aws_apigatewayv2_api` | `google_api_gateway_gateway` | `azurerm_api_management` |
| **Networking**| [`multicloud_cdn_distribution`](docs/resources/cdn_distribution.md) | `aws_cloudfront_distribution` | `google_compute_backend_service` | `azurerm_cdn_endpoint` |
| **Networking**| [`multicloud_direct_connect`](docs/resources/direct_connect.md) | `aws_dx_connection` | `google_compute_interconnect_attachment` | `azurerm_express_route_circuit` |
| **Networking**| [`multicloud_flow_log`](docs/resources/flow_log.md) | `aws_flow_log` | VPC Flow Logs | `azurerm_network_watcher_flow_log` |
| **Networking**| [`multicloud_global_anycast_ip`](docs/resources/global_anycast_ip.md) | `aws_globalaccelerator_accelerator` | `google_compute_global_address` | `azurerm_traffic_manager_profile` |
| **Networking**| [`multicloud_graphql_api`](docs/resources/graphql_api.md) | `aws_appsync_graphql_api` | `google_apigee_environment` | `azurerm_api_management_api` |
| **Networking**| [`multicloud_ingress_certificate_map`](docs/resources/ingress_certificate_map.md) | ALB Listener Certificate | `google_certificate_manager_certificate_map` | App Gateway / Front Door TLS Binding |
| **Networking**| [`multicloud_load_balancer`](docs/resources/load_balancer.md) | `aws_lb` | `google_compute_forwarding_rule` | `azurerm_lb` |
| **Networking**| [`multicloud_nat_gateway`](docs/resources/nat_gateway.md) | `aws_nat_gateway` | `google_compute_router_nat` | `azurerm_nat_gateway` |
| **Networking**| [`multicloud_network_firewall`](docs/resources/network_firewall.md) | `aws_networkfirewall_firewall` | `google_network_security_firewall_endpoint` | `azurerm_firewall` |
| **Networking**| [`multicloud_private_endpoint`](docs/resources/private_endpoint.md) | `aws_vpc_endpoint` | `google_compute_global_forwarding_rule` | `azurerm_private_endpoint` |
| **Networking**| [`multicloud_private_service`](docs/resources/private_service.md) | `aws_vpc_endpoint_service` | `google_compute_service_attachment` | `azurerm_private_link_service` |
| **Networking**| [`multicloud_route_table`](docs/resources/route_table.md) | `aws_route_table` | `google_compute_route` | `azurerm_route_table` |
| **Networking**| [`multicloud_service_mesh`](docs/resources/service_mesh.md) | `aws_appmesh_mesh` | `google_network_services_mesh` | `azurerm_kubernetes_fleet_manager` |
| **Networking**| [`multicloud_static_ip`](docs/resources/static_ip.md) | `aws_eip` | `google_compute_address` | `azurerm_public_ip` |
| **Networking**| [`multicloud_subnet`](docs/resources/subnet.md) | `aws_subnet` | `google_compute_subnetwork` | `azurerm_subnet` |
| **Networking**| [`multicloud_transit_gateway`](docs/resources/transit_gateway.md) | `aws_ec2_transit_gateway` | `google_network_connectivity_hub` | `azurerm_virtual_wan` |
| **Networking**| [`multicloud_virtual_network`](docs/resources/virtual_network.md) | `aws_vpc` | `google_compute_network` | `azurerm_virtual_network` |
| **Networking**| [`multicloud_vpc_peering`](docs/resources/vpc_peering.md) | `aws_vpc_peering_connection` | `google_compute_network_peering` | `azurerm_virtual_network_peering` |
| **Networking**| [`multicloud_vpn_gateway`](docs/resources/vpn_gateway.md) | `aws_vpn_gateway` | `google_compute_vpn_gateway` | `azurerm_virtual_network_gateway` |
| **Observability**| [`multicloud_distributed_tracing`](docs/resources/distributed_tracing.md)| `aws_xray_sampling_rule` | `google_cloud_trace_config` | `azurerm_application_insights` |
| **Observability**| [`multicloud_log_workspace`](docs/resources/log_workspace.md)| `aws_cloudwatch_log_group` | `google_logging_project_sink` | `azurerm_log_analytics_workspace` |
| **Observability**| [`multicloud_metric_alert`](docs/resources/metric_alert.md)| `aws_cloudwatch_metric_alarm` | `google_monitoring_alert_policy` | `azurerm_monitor_metric_alert` |
| **Observability**| [`multicloud_monitoring_dashboard`](docs/resources/monitoring_dashboard.md)| `aws_cloudwatch_dashboard` | `google_monitoring_dashboard` | `azurerm_portal_dashboard` |
| **Observability**| [`multicloud_notification_channel`](docs/resources/notification_channel.md)| `aws_sns_topic_subscription` | `google_monitoring_notification_channel` | `azurerm_monitor_action_group` |
| **Observability**| [`multicloud_synthetic_canary`](docs/resources/synthetic_canary.md)| `aws_synthetics_canary` | `google_monitoring_uptime_check_config` | `azurerm_application_insights_standard_web_test` |
| **Security** | [`multicloud_app_config`](docs/resources/app_config.md) | `aws_ssm_parameter` | `google_runtimeconfig_config` | `azurerm_app_configuration` |
| **Security** | [`multicloud_audit_trail`](docs/resources/audit_trail.md) | `aws_cloudtrail` | `google_logging_project_sink` | `azurerm_monitor_diagnostic_setting` |
| **Security** | [`multicloud_bastion_host`](docs/resources/bastion_host.md) | `aws_ec2_instance_connect_endpoint` | `google_iap_tunnel` | `azurerm_bastion_host` |
| **Security** | [`multicloud_ddos_protection`](docs/resources/ddos_protection.md) | `aws_shield_protection` | `google_compute_security_policy` | `azurerm_network_ddos_protection_plan` |
| **Security** | [`multicloud_kms_key`](docs/resources/kms_key.md) | `aws_kms_key` | `google_kms_crypto_key` | `azurerm_key_vault_key` |
| **Security** | [`multicloud_kms_policy`](docs/resources/kms_policy.md) | `aws_kms_key_policy` | `google_kms_crypto_key_iam_binding` | `azurerm_key_vault_access_policy` |
| **Security** | [`multicloud_private_ca`](docs/resources/private_ca.md) | `aws_acmpca_certificate_authority` | `google_privateca_certificate_authority` | Key Vault Managed HSM CA |
| **Security** | [`multicloud_secret`](docs/resources/secret.md) | `aws_secretsmanager_secret` | `google_secret_manager_secret` | `azurerm_key_vault_secret` |
| **Security** | [`multicloud_secret_rotator`](docs/resources/secret_rotator.md) | `aws_secretsmanager_secret_rotation`| `google_secret_manager_secret` | `azurerm_key_vault_secret` |
| **Security** | [`multicloud_security_center`](docs/resources/security_center.md) | `aws_securityhub_account` | `google_scc_source` | `azurerm_security_center_subscription_pricing` |
| **Security** | [`multicloud_security_group`](docs/resources/security_group.md) | `aws_security_group` | `google_compute_firewall` | `azurerm_network_security_group` |
| **Security** | [`multicloud_tls_certificate`](docs/resources/tls_certificate.md) | `aws_acm_certificate` | `google_certificate_manager_certificate` | `azurerm_key_vault_certificate` |
| **Security** | [`multicloud_waf_policy`](docs/resources/waf_policy.md) | `aws_wafv2_web_acl` | `google_compute_security_policy` | `azurerm_web_application_firewall_policy` |
| **Storage** | [`multicloud_block_volume`](docs/resources/block_volume.md) | `aws_ebs_volume` | `google_compute_disk` | `azurerm_managed_disk` |
| **Storage** | [`multicloud_shared_filesystem`](docs/resources/shared_filesystem.md) | `aws_efs_file_system` | `google_filestore_instance` | `azurerm_storage_share` |
| **Storage** | [`multicloud_storage_bucket`](docs/resources/storage_bucket.md) | `aws_s3_bucket` | `google_storage_bucket` | `azurerm_storage_container` |
| **Storage** | [`multicloud_storage_inventory_report`](docs/resources/storage_inventory_report.md) | `aws_s3_bucket_inventory` | `google_storage_inventory_report_config` | `azurerm_storage_blob_inventory_policy` |
| **Storage** | [`multicloud_storage_lifecycle_policy`](docs/resources/storage_lifecycle_policy.md) | `aws_s3_bucket_lifecycle_configuration` | GCS `lifecycle_rule` | `azurerm_storage_management_policy` |
| **Storage** | [`multicloud_storage_transfer_job`](docs/resources/storage_transfer_job.md) | `aws_datasync_task` | `google_storage_transfer_job` | `azurerm_storage_sync` |

### Unified Data Sources (10)

| Data Source | Purpose |
| :--- | :--- |
| [`multicloud_resource`](docs/data-sources/resource.md) | Queries live or mock state and status for any existing cloud resource. |
| [`multicloud_cost_estimate`](docs/data-sources/cost_estimate.md) | Calculates monthly USD cost estimates and Arm64 optimization savings. |
| [`multicloud_region_map`](docs/data-sources/region_map.md) | Translates logical regions (`us-east`, `eu-west`) into canonical AWS, GCP, and Azure regions & AZs. |
| [`multicloud_instance_types`](docs/data-sources/instance_types.md) | Resolves vCPU/RAM/architecture (`x86_64`, `arm64`, `gpu`) requirements into native SKUs. |
| [`multicloud_compliance_audit`](docs/data-sources/compliance_audit.md) | Runs CIS Benchmarks, policy checks, and optional OPA Rego evaluation in HCL. |
| [`multicloud_kms_compliance`](docs/data-sources/kms_compliance.md) | Verifies Customer-Managed KMS Key (CMK) usage and 90-day key rotation. |
| [`multicloud_secret_value`](docs/data-sources/secret_value.md) | Reads secret versions across AWS/GCP/Azure (`Sensitive: true`). |
| [`multicloud_ip_ranges`](docs/data-sources/ip_ranges.md) | Returns published IPv4/IPv6 CIDR blocks for cloud compute/storage/API allowlisting. |
| [`multicloud_availability_zones`](docs/data-sources/availability_zones.md) | Lists availability zones for a target cloud provider and region. |
| [`multicloud_carbon_estimate`](docs/data-sources/carbon_estimate.md) | Estimates monthly regional carbon footprint (`kg CO2eq`) and suggests greener regions. |

---

## HCL Configuration Example

```hcl
terraform {
  required_providers {
    multicloud = {
      source  = "abmarcum/multicloud"
      version = "0.1.0"
    }
  }
}

provider "multicloud" {
  # Default: Live Cloud API Mode (set to true for offline CI/CD simulation)
  mock_mode = false

  aws {
    region     = "us-west-2"
    access_key = var.aws_access_key
    secret_key = var.aws_secret_key
  }
  gcp {
    project     = "my-gcp-project"
    region      = "us-central1"
    credentials = var.gcp_credentials
  }
  azure {
    subscription_id = var.azure_subscription_id
    tenant_id       = var.azure_tenant_id
    client_id       = var.azure_client_id
    client_secret   = var.azure_client_secret
    resource_group  = "rg-multicloud"
  }

  default_tags = {
    environment = "production"
    managed_by  = "terraform"
    owner       = "platform-team"
  }
}

# Object Storage on AWS S3 with Escape-Hatch extra_config
resource "multicloud_storage_bucket" "aws_storage" {
  provider_type      = "aws"
  bucket_name        = "my-prod-data-bucket-aws"
  region             = "us-west-2"
  versioning_enabled = true
  encryption_enabled = true

  extra_config = {
    "aws_s3_bucket_key_enabled" = "true"
    "aws_force_destroy"         = "true"
  }
}

# Object Storage on GCP Cloud Storage with Escape-Hatch extra_config
resource "multicloud_storage_bucket" "gcp_storage" {
  provider_type      = "gcp"
  bucket_name        = "my-prod-data-bucket-gcp"
  region             = "us-central1"
  versioning_enabled = true
  encryption_enabled = true

  extra_config = {
    "gcp_storage_class" = "NEARLINE"
  }
}

# Intel Xeon Virtual Machine with Explicit Instance Type
resource "multicloud_virtual_machine" "aws_intel_compute" {
  provider_type = "aws"
  vm_name       = "prod-intel-workload"
  region        = "us-west-2"
  instance_type = "m6i.large" # 3rd Gen Intel Xeon Platinum 8375C (Ice Lake)
}

# Multi-Cloud Disaster Recovery Failover Policy
resource "multicloud_failover_policy" "prod_dr_policy" {
  policy_name      = "global-app-failover"
  primary_cloud    = "aws"
  failover_cloud   = "gcp"
  health_check_url = "https://app.example.com/healthz"
  auto_failover    = true
}
```

---

## Developer Tooling Guide

### 1. Provider HCL & State Converter CLI (`tools/cmd/tf-migrate`)
Converts legacy AWS, GCP, and Azure HCL manifests into unified `multicloud_*` definitions and generates state migration scripts:

```bash
go run ./tools/cmd/tf-migrate --input-dir ./legacy_tf --out-file multicloud_migrated.tf --migrate-state
```

### 2. Documentation Generator (`tools/cmd/gen-docs`)
Generates standard HashiCorp Terraform Registry markdown documentation for all 96 unified resources:

```bash
go run ./tools/cmd/gen-docs
```

### 3. Code Coverage Quality Gate (`tools/cmd/gen-coverage`)
Generates statement coverage HTML reports and enforces a 90%+ quality gate threshold:

```bash
go run ./tools/cmd/gen-coverage
```

### 4. Software Bill of Materials (SBOM) Generator (`tools/cmd/gen-sbom`)
Generates SPDX 2.3 / CycloneDX supply chain SBOM JSON manifests:

```bash
go run ./tools/cmd/gen-sbom
```

### 5. Drift Detector CLI (`tools/cmd/drift-detector`)
Runs automated continuous drift detection comparing live cloud state against `.tfstate`:

```bash
go run ./tools/cmd/drift-detector
```

### 6. Interactive Terminal TUI Inspector (`tools/cmd/tui`)
Runs interactive terminal inspection for cost estimates, CIS security findings, and architecture optimization suggestions:

```bash
go run ./tools/cmd/tui
```

---

## Building and Testing

### Build Executable
```bash
# Build provider binary
go build -o terraform-provider-multicloud .
```

### Run Unit, Acceptance, Security & Benchmark Tests
```bash
# Execute full unit & acceptance test suite with race detector
TF_ACC=1 go test -race -count=1 ./...

# Execute static analysis and security scans
go vet ./...
go run github.com/securego/gosec/v2/cmd/gosec@latest ./...
go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# Execute sanitizer fuzz testing
go test -fuzz=FuzzSanitizeResourceName -fuzztime=10s ./internal/cloud/sanitizer/...

# Execute performance benchmarks
go test -bench=. -benchmem ./internal/cloud/sanitizer/...
```

---

## License

This project is licensed under the [MIT License](LICENSE).
