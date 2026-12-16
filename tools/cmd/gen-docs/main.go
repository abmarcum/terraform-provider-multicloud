package main

import (
	"fmt"
	"os"
	"path/filepath"
)

type ResourceMeta struct {
	Name            string
	Category        string
	Description     string
	AWS             string
	GCP             string
	Azure           string
	Attributes      []string
	BasicExample    string
	AdvancedExample string
	HowItWorks      string
}

func main() {
	fmt.Println("======================================================================")
	fmt.Println("  AUTOMATED TERRAFORM REGISTRY DOCUMENTATION GENERATOR (96 RESOURCES)")
	fmt.Println("======================================================================")

	docsDir := "docs/resources"
	/* #nosec G301 */
	if err := os.MkdirAll(docsDir, 0750); err != nil {
		fmt.Printf("Error creating docs directory: %v\n", err)
		os.Exit(1)
	}

	resources := []ResourceMeta{
		{
			Name:        "storage_bucket",
			Category:    "Storage",
			Description: "Unified Object Storage Bucket supporting AWS S3, GCP Cloud Storage, and Azure Storage Container.",
			AWS:         "aws_s3_bucket",
			GCP:         "google_storage_bucket",
			Azure:       "azurerm_storage_container",
			HowItWorks:  "The `multicloud_storage_bucket` resource provisions object storage containers across AWS, GCP, and Azure. It sanitizes bucket names to meet cloud-specific DNS constraints, enables versioning and server-side encryption pre-apply, and maps extra S3/GCS/ARM settings via `extra_config`.",
			Attributes:  []string{"`bucket_name` (String, Required) Name of the storage bucket.", "`versioning_enabled` (Bool, Optional) Enable object versioning.", "`encryption_enabled` (Bool, Optional) Enable server-side encryption."},
			BasicExample: `resource "multicloud_storage_bucket" "aws_basic" {
  provider_type      = "aws"
  bucket_name        = "my-app-storage-bucket-aws"
  region             = "us-west-2"
  versioning_enabled = true
  encryption_enabled = true
}`,
			AdvancedExample: `resource "multicloud_storage_bucket" "gcp_advanced" {
  provider_type      = "gcp"
  bucket_name        = "my-app-storage-bucket-gcp"
  region             = "us-central1"
  versioning_enabled = true
  encryption_enabled = true

  extra_config = {
    "gcp_storage_class" = "NEARLINE"
    "gcp_location_type" = "dual-region"
  }
}`,
		},
		{
			Name:        "virtual_machine",
			Category:    "Compute",
			Description: "Unified Virtual Machine Compute Instance supporting AWS EC2, GCP Compute Engine, and Azure VMs.",
			AWS:         "aws_instance",
			GCP:         "google_compute_instance",
			Azure:       "azurerm_linux_virtual_machine",
			HowItWorks:  "The `multicloud_virtual_machine` resource maps standardized compute tier profiles ('small', 'medium', 'large') to native instance types (`t3.medium`, `e2-standard-2`, `Standard_B2s`). It manages SSH key deployment, VPC subnet association, and tags across AWS, GCP, and Azure.",
			Attributes:  []string{"`vm_name` (String, Required) Virtual machine instance name.", "`size_tier` (String, Optional) Instance tier ('small', 'medium', 'large').", "`image_id` (String, Optional) Custom image ID.", "`subnet_id` (String, Optional) VPC subnet ID.", "`ssh_public_key` (String, Optional, Sensitive) Public SSH key."},
			BasicExample: `resource "multicloud_virtual_machine" "gcp_basic" {
  provider_type = "gcp"
  vm_name       = "web-server-gcp"
  size_tier     = "medium"
  region        = "us-central1"
}`,
			AdvancedExample: `resource "multicloud_virtual_machine" "aws_advanced" {
  provider_type = "aws"
  vm_name       = "database-host-aws"
  size_tier     = "large"
  region        = "us-west-2"
  subnet_id     = "subnet-0123456789abcdef0"

  extra_config = {
    "aws_ebs_optimized" = "true"
    "aws_monitoring"    = "detailed"
  }
}`,
		},
		{
			Name:        "failover_policy",
			Category:    "Disaster Recovery",
			Description: "Unified Active-Passive Disaster Recovery Failover Policy.",
			AWS:         "Route53 Failover Routing",
			GCP:         "Cloud DNS Failover Policy",
			Azure:       "Azure Traffic Manager",
			HowItWorks:  "The `multicloud_failover_policy` resource configures global active-passive routing between primary and secondary clouds. During runtime, managed cloud DNS edge networks (AWS Route 53, GCP Cloud DNS, Azure Traffic Manager) probe `health_check_url` every 10-30s. If the primary cloud fails, traffic is automatically diverted to the failover cloud without local agent dependencies.",
			Attributes:  []string{"`policy_name` (String, Required) Policy identifier.", "`primary_cloud` (String, Required) Primary cloud provider ('aws', 'gcp', 'azure').", "`failover_cloud` (String, Required) Backup cloud provider.", "`health_check_url` (String, Optional) Endpoint URL.", "`auto_failover` (Bool, Optional) Automated failover status."},
			BasicExample: `resource "multicloud_failover_policy" "basic" {
  policy_name      = "global-app-failover"
  primary_cloud    = "aws"
  failover_cloud   = "gcp"
  health_check_url = "https://app.example.com/healthz"
  auto_failover    = true
}`,
			AdvancedExample: `resource "multicloud_failover_policy" "azure_advanced" {
  policy_name      = "enterprise-multi-cloud-dr"
  primary_cloud    = "azure"
  failover_cloud   = "aws"
  health_check_url = "https://api.example.com/healthz"
  auto_failover    = true

  extra_config = {
    "azure_routing_method" = "Performance"
    "azure_ttl"            = "60"
  }
}`,
		},
		{
			Name:        "data_sync",
			Category:    "Replication",
			Description: "Multi-cloud object storage background data sync.",
			AWS:         "S3 Cross-Region Replication",
			GCP:         "Storage Transfer Service",
			Azure:       "Azure Storage Sync",
			HowItWorks:  "The `multicloud_data_sync` resource orchestrates cloud-native background object replication jobs between source and destination storage buckets across cloud boundaries using S3 Replication, GCP Storage Transfer Service, or Azure Storage Sync.",
			Attributes:  []string{"`sync_name` (String, Required) Task identifier.", "`source_bucket` (String, Optional) Source URI.", "`destination_bucket` (String, Optional) Destination URI.", "`schedule_cron` (String, Optional) Cron schedule."},
			BasicExample: `resource "multicloud_data_sync" "basic" {
  provider_type      = "aws"
  sync_name          = "s3-to-gcs-sync"
  source_bucket      = "s3://my-source-bucket"
  destination_bucket = "gs://my-dest-bucket"
}`,
			AdvancedExample: `resource "multicloud_data_sync" "advanced" {
  provider_type      = "gcp"
  sync_name          = "nightly-analytics-sync"
  source_bucket      = "gs://prod-logs-bucket"
  destination_bucket = "s3://analytics-archive-bucket"
  schedule_cron      = "0 2 * * *"

  extra_config = {
    "gcp_overwrite_objects" = "true"
  }
}`,
		},
		{
			Name:        "identity_federation",
			Category:    "Security",
			Description: "Multi-cloud OIDC workload identity federation.",
			AWS:         "IAM OIDC Provider",
			GCP:         "Workload Identity",
			Azure:       "Entra ID Workload Identity",
			HowItWorks:  "The `multicloud_identity_federation` resource configures passwordless OIDC workload identity trusts across AWS IAM OIDC, GCP Workload Identity, and Azure Entra ID, allowing external workloads (e.g. Kubernetes, GitHub Actions) to authenticate securely without long-lived static secrets.",
			Attributes:  []string{"`federation_name` (String, Required) Federation identifier.", "`issuer_url` (String, Optional) OIDC issuer URL.", "`client_id_list` (List[String], Optional) Target client IDs."},
			BasicExample: `resource "multicloud_identity_federation" "basic" {
  provider_type   = "aws"
  federation_name = "k8s-oidc"
  issuer_url      = "https://container.googleapis.com/v1/projects/my-proj/locations/us-central1/clusters/my-cluster"
}`,
			AdvancedExample: `resource "multicloud_identity_federation" "azure_advanced" {
  provider_type   = "azure"
  federation_name = "github-actions-federation"
  issuer_url      = "https://token.actions.githubusercontent.com"

  extra_config = {
    "azure_audience" = "api://AzureADTokenExchange"
  }
}`,
		},
		{
			Name:        "secret_rotator",
			Category:    "Security",
			Description: "Multi-cloud automated secret key rotator schedule.",
			AWS:         "Secrets Manager Rotation",
			GCP:         "Secret Manager Rotation",
			Azure:       "Key Vault Secret Rotation",
			HowItWorks:  "The `multicloud_secret_rotator` resource configures automated secret rotation schedules in AWS Secrets Manager, GCP Secret Manager, and Azure Key Vault, triggering key generation functions at specified interval days.",
			Attributes:  []string{"`rotator_name` (String, Required) Schedule identifier.", "`secret_id` (String, Optional) Target secret ID.", "`rotation_days` (Int64, Optional) Interval in days."},
			BasicExample: `resource "multicloud_secret_rotator" "basic" {
  provider_type = "aws"
  rotator_name  = "db-key-rotator"
  rotation_days = 90
}`,
			AdvancedExample: `resource "multicloud_secret_rotator" "advanced" {
  provider_type = "azure"
  rotator_name  = "api-key-rotator-azure"
  rotation_days = 30

  extra_config = {
    "azure_notify_before_expiry" = "P7D"
  }
}`,
		},
		{
			Name:        "auto_scaling_group",
			Category:    "Compute",
			Description: "Unified Compute Auto Scaling Group.",
			AWS:         "aws_autoscaling_group",
			GCP:         "google_compute_instance_group_manager",
			Azure:       "azurerm_linux_virtual_machine_scale_set",
			HowItWorks:  "The `multicloud_auto_scaling_group` resource provisions dynamic compute scale groups across AWS ASGs, GCP Instance Group Managers, and Azure VM Scale Sets, managing minimum, maximum, and desired node capacities.",
			Attributes:  []string{"`group_name` (String, Required) Group name.", "`min_size` (Int64, Optional) Minimum capacity.", "`max_size` (Int64, Optional) Maximum capacity.", "`desired_capacity` (Int64, Optional) Desired capacity."},
			BasicExample: `resource "multicloud_auto_scaling_group" "basic" {
  provider_type    = "aws"
  group_name       = "web-asg"
  min_size         = 2
  max_size         = 10
  desired_capacity = 4
}`,
			AdvancedExample: `resource "multicloud_auto_scaling_group" "gcp_advanced" {
  provider_type    = "gcp"
  group_name       = "frontend-mig-gcp"
  min_size         = 3
  max_size         = 15
  desired_capacity = 5

  extra_config = {
    "gcp_target_cpu_utilization" = "0.75"
  }
}`,
		},
		{
			Name:        "serverless_function",
			Category:    "Compute",
			Description: "Unified Serverless Event Function.",
			AWS:         "aws_lambda_function",
			GCP:         "google_cloudfunctions2_function",
			Azure:       "azurerm_linux_function_app",
			HowItWorks:  "The `multicloud_serverless_function` resource provisions event-driven serverless code execution units across AWS Lambda, GCP Cloud Functions v2, and Azure Function Apps, managing runtimes, memory limits, and environment variables.",
			Attributes:  []string{"`function_name` (String, Required) Function name.", "`runtime` (String, Optional) Runtime environment.", "`handler` (String, Optional) Entrypoint handler.", "`memory_size_mb` (Int64, Optional) Memory in MB.", "`timeout_seconds` (Int64, Optional) Timeout in seconds."},
			BasicExample: `resource "multicloud_serverless_function" "basic" {
  provider_type   = "aws"
  function_name   = "image-resizer"
  runtime         = "python3.11"
  handler         = "main.handler"
  memory_size_mb  = 512
}`,
			AdvancedExample: `resource "multicloud_serverless_function" "gcp_advanced" {
  provider_type   = "gcp"
  function_name   = "event-processor-gcp"
  runtime         = "nodejs20"
  handler         = "processEvent"
  memory_size_mb  = 1024
  timeout_seconds = 60

  extra_config = {
    "gcp_max_instance_count" = "50"
  }
}`,
		},
		{
			Name:        "virtual_network",
			Category:    "Network",
			Description: "Unified Virtual Network (VPC / VNet).",
			AWS:         "aws_vpc",
			GCP:         "google_compute_network",
			Azure:       "azurerm_virtual_network",
			HowItWorks:  "The `multicloud_virtual_network` resource provisions isolated virtual private networks across AWS VPCs, GCP VPC Networks, and Azure VNets, configuring CIDR address spaces and network routing boundaries.",
			Attributes:  []string{"`network_name` (String, Required) Network identifier.", "`cidr_block` (String, Optional) IPv4 CIDR range."},
			BasicExample: `resource "multicloud_virtual_network" "basic" {
  provider_type = "aws"
  network_name  = "prod-vpc"
  cidr_block    = "10.0.0.0/16"
}`,
			AdvancedExample: `resource "multicloud_virtual_network" "azure_advanced" {
  provider_type = "azure"
  network_name  = "corp-vnet-azure"
  cidr_block    = "172.16.0.0/12"

  extra_config = {
    "azure_enable_ddos_protection" = "true"
  }
}`,
		},
		{
			Name:        "subnet",
			Category:    "Network",
			Description: "Unified Subnetwork.",
			AWS:         "aws_subnet",
			GCP:         "google_compute_subnetwork",
			Azure:       "azurerm_subnet",
			HowItWorks:  "The `multicloud_subnet` resource provisions subnets within virtual networks across AWS Subnets, GCP Subnetworks, and Azure Subnets, associating IPv4 CIDR blocks and availability zone placement.",
			Attributes:  []string{"`subnet_name` (String, Required) Subnet identifier.", "`vpc_id` (String, Optional) Parent VPC ID.", "`cidr_block` (String, Optional) Subnet CIDR block.", "`availability_zone` (String, Optional) AZ placement."},
			BasicExample: `resource "multicloud_subnet" "basic" {
  provider_type     = "gcp"
  subnet_name       = "public-subnet-1"
  cidr_block        = "10.0.1.0/24"
  availability_zone = "us-central1-a"
}`,
			AdvancedExample: `resource "multicloud_subnet" "aws_advanced" {
  provider_type     = "aws"
  subnet_name       = "private-subnet-az2"
  cidr_block        = "10.0.2.0/24"
  availability_zone = "us-west-2b"

  extra_config = {
    "aws_map_public_ip_on_launch" = "false"
  }
}`,
		},
		{
			Name:        "static_ip",
			Category:    "Network",
			Description: "Unified Static Elastic IP Address.",
			AWS:         "aws_eip",
			GCP:         "google_compute_address",
			Azure:       "azurerm_public_ip",
			HowItWorks:  "The `multicloud_static_ip` resource allocates static public IPv4 addresses across AWS Elastic IPs, GCP Compute Addresses, and Azure Public IPs.",
			Attributes:  []string{"`ip_name` (String, Required) IP name.", "`allocation_type` (String, Optional) 'static' or 'dynamic'."},
			BasicExample: `resource "multicloud_static_ip" "basic" {
  provider_type   = "azure"
  ip_name         = "app-public-ip"
  allocation_type = "static"
}`,
			AdvancedExample: `resource "multicloud_static_ip" "gcp_advanced" {
  provider_type   = "gcp"
  ip_name         = "lb-static-ip-gcp"
  allocation_type = "static"

  extra_config = {
    "gcp_network_tier" = "PREMIUM"
  }
}`,
		},
		{
			Name:        "nat_gateway",
			Category:    "Network",
			Description: "Unified NAT Gateway.",
			AWS:         "aws_nat_gateway",
			GCP:         "google_compute_router_nat",
			Azure:       "azurerm_nat_gateway",
			HowItWorks:  "The `multicloud_nat_gateway` resource provisions outbound Network Address Translation (NAT) gateways across AWS NAT Gateways, GCP Cloud NAT, and Azure NAT Gateways to grant private subnet workloads internet egress.",
			Attributes:  []string{"`gateway_name` (String, Required) Gateway name.", "`subnet_id` (String, Optional) Target Subnet ID.", "`allocation_id` (String, Optional) Static IP ID."},
			BasicExample: `resource "multicloud_nat_gateway" "basic" {
  provider_type = "aws"
  gateway_name  = "main-nat-gw"
}`,
			AdvancedExample: `resource "multicloud_nat_gateway" "advanced" {
  provider_type = "aws"
  gateway_name  = "ha-nat-gw"
  subnet_id     = "subnet-abc12345"

  extra_config = {
    "aws_secondary_allocation_ids" = "eipalloc-98765432"
  }
}`,
		},
		{
			Name:        "route_table",
			Category:    "Network",
			Description: "Unified Routing Table.",
			AWS:         "aws_route_table",
			GCP:         "google_compute_route",
			Azure:       "azurerm_route_table",
			HowItWorks:  "The `multicloud_route_table` resource configures routing rules and gateway associations for virtual networks across AWS Route Tables, GCP Compute Routes, and Azure Route Tables.",
			Attributes:  []string{"`table_name` (String, Required) Table identifier.", "`vpc_id` (String, Optional) Parent VPC ID."},
			BasicExample: `resource "multicloud_route_table" "basic" {
  provider_type = "aws"
  table_name    = "private-route-table"
}`,
			AdvancedExample: `resource "multicloud_route_table" "advanced" {
  provider_type = "azure"
  table_name    = "spoke-vnet-routes"

  extra_config = {
    "azure_disable_bgp_route_propagation" = "true"
  }
}`,
		},
		{
			Name:        "load_balancer",
			Category:    "Network",
			Description: "Unified Network / Application Load Balancer.",
			AWS:         "aws_lb",
			GCP:         "google_compute_forwarding_rule",
			Azure:       "azurerm_lb",
			HowItWorks:  "The `multicloud_load_balancer` resource provisions layer 4 (Network) and layer 7 (Application) load balancers across AWS ALB/NLB, GCP Forwarding Rules, and Azure Load Balancers.",
			Attributes:  []string{"`balancer_name` (String, Required) Load balancer name.", "`balancer_type` (String, Optional) 'application' or 'network'.", "`subnet_ids` (List[String], Optional) Target Subnet IDs."},
			BasicExample: `resource "multicloud_load_balancer" "basic" {
  provider_type = "gcp"
  balancer_name = "ingress-lb"
  balancer_type = "application"
}`,
			AdvancedExample: `resource "multicloud_load_balancer" "aws_advanced" {
  provider_type = "aws"
  balancer_name = "alb-external-aws"
  balancer_type = "application"

  extra_config = {
    "aws_idle_timeout"             = "60"
    "aws_enable_deletion_protection" = "true"
  }
}`,
		},
		{
			Name:        "api_gateway",
			Category:    "Network",
			Description: "Unified API Gateway Endpoint Manager.",
			AWS:         "aws_apigatewayv2_api",
			GCP:         "google_api_gateway_gateway",
			Azure:       "azurerm_api_management",
			HowItWorks:  "The `multicloud_api_gateway` resource provisions API gateway endpoints across AWS API Gateway v2, GCP API Gateway, and Azure API Management (APIM), exposing public HTTPS endpoints.",
			Attributes:  []string{"`api_name` (String, Required) API Gateway name.", "`protocol_type` (String, Optional) 'HTTP', 'REST', or 'WEBSOCKET'.", "`api_endpoint` (String, Read-Only) Computed HTTPS URL."},
			BasicExample: `resource "multicloud_api_gateway" "basic" {
  provider_type = "aws"
  api_name      = "customer-api"
  protocol_type = "HTTP"
}`,
			AdvancedExample: `resource "multicloud_api_gateway" "azure_advanced" {
  provider_type = "azure"
  api_name      = "apim-gateway-azure"
  protocol_type = "REST"

  extra_config = {
    "azure_publisher_email" = "admin@example.com"
    "azure_publisher_name"  = "Platform Team"
  }
}`,
		},
		{
			Name:        "cdn_distribution",
			Category:    "Network",
			Description: "Unified Content Delivery Network (CDN) Distribution.",
			AWS:         "aws_cloudfront_distribution",
			GCP:         "google_compute_backend_service",
			Azure:       "azurerm_cdn_endpoint",
			HowItWorks:  "The `multicloud_cdn_distribution` resource provisions edge caching content delivery distributions across AWS CloudFront, GCP Cloud CDN, and Azure CDN Endpoints.",
			Attributes:  []string{"`distribution_name` (String, Required) CDN name.", "`origin_domain` (String, Optional) Origin host domain.", "`enabled` (Bool, Optional) CDN status."},
			BasicExample: `resource "multicloud_cdn_distribution" "basic" {
  provider_type     = "aws"
  distribution_name = "assets-cdn"
  origin_domain     = "my-bucket.s3.amazonaws.com"
  enabled           = true
}`,
			AdvancedExample: `resource "multicloud_cdn_distribution" "advanced" {
  provider_type     = "aws"
  distribution_name = "global-media-cdn"
  origin_domain     = "media.example.com"
  enabled           = true

  extra_config = {
    "aws_price_class" = "PriceClass_100"
    "aws_ipv6_enabled" = "true"
  }
}`,
		},
		{
			Name:        "vpn_gateway",
			Category:    "Network",
			Description: "Unified Virtual Private Network (VPN) Gateway.",
			AWS:         "aws_vpn_gateway",
			GCP:         "google_compute_vpn_gateway",
			Azure:       "azurerm_virtual_network_gateway",
			HowItWorks:  "The `multicloud_vpn_gateway` resource provisions encrypted IPsec VPN gateways across AWS VPN Gateways, GCP Cloud VPN, and Azure VNet Gateways to connect hybrid on-premises sites to cloud networks.",
			Attributes:  []string{"`gateway_name` (String, Required) Gateway name.", "`vpc_id` (String, Optional) Target VPC ID.", "`tunnel_ip` (String, Optional) Remote tunnel IP."},
			BasicExample: `resource "multicloud_vpn_gateway" "basic" {
  provider_type = "aws"
  gateway_name  = "office-vpn"
}`,
			AdvancedExample: `resource "multicloud_vpn_gateway" "advanced" {
  provider_type = "gcp"
  gateway_name  = "hybrid-cloud-vpn"
  tunnel_ip     = "203.0.113.50"

  extra_config = {
    "gcp_ike_version" = "2"
  }
}`,
		},
		{
			Name:        "db_instance",
			Category:    "Database",
			Description: "Unified Relational Database Instance (SQL).",
			AWS:         "aws_db_instance",
			GCP:         "google_sql_database_instance",
			Azure:       "azurerm_postgresql_server",
			HowItWorks:  "The `multicloud_db_instance` resource provisions managed relational database instances across AWS RDS, GCP Cloud SQL, and Azure PostgreSQL/MySQL servers, configuring storage, engine versions, and Multi-AZ replication.",
			Attributes:  []string{"`instance_name` (String, Required) DB instance name.", "`engine` (String, Optional) 'postgres', 'mysql', or 'sqlserver'.", "`engine_version` (String, Optional) Version.", "`size_tier` (String, Optional) Size tier ('small', 'medium', 'large').", "`storage_gb` (Int64, Optional) Storage in GB.", "`multi_az` (Bool, Optional) High availability.", "`backup_retention_days` (Int64, Optional) Retention days."},
			BasicExample: `resource "multicloud_db_instance" "basic" {
  provider_type        = "aws"
  instance_name        = "prod-db"
  engine               = "postgres"
  engine_version       = "15.2"
  size_tier            = "medium"
  storage_gb           = 100
  multi_az             = true
  backup_retention_days = 7
}`,
			AdvancedExample: `resource "multicloud_db_instance" "gcp_advanced" {
  provider_type        = "gcp"
  instance_name        = "cloudsql-postgres-gcp"
  engine               = "postgres"
  engine_version       = "14"
  size_tier            = "large"
  storage_gb           = 250
  multi_az             = true
  backup_retention_days = 14

  extra_config = {
    "gcp_database_flags" = "max_connections=200"
  }
}`,
		},
		{
			Name:        "nosql_table",
			Category:    "Database",
			Description: "Unified NoSQL Document / Key-Value Database Table.",
			AWS:         "aws_dynamodb_table",
			GCP:         "google_firestore_database",
			Azure:       "azurerm_cosmosdb_account",
			HowItWorks:  "The `multicloud_nosql_table` resource provisions schemaless NoSQL tables across AWS DynamoDB, GCP Firestore, and Azure Cosmos DB.",
			Attributes:  []string{"`table_name` (String, Required) Table name.", "`hash_key` (String, Optional) Partition hash key.", "`range_key` (String, Optional) Sort range key.", "`billing_mode` (String, Optional) 'PAY_PER_REQUEST' or 'PROVISIONED'."},
			BasicExample: `resource "multicloud_nosql_table" "basic" {
  provider_type = "aws"
  table_name    = "user-sessions"
  hash_key      = "session_id"
  billing_mode  = "PAY_PER_REQUEST"
}`,
			AdvancedExample: `resource "multicloud_nosql_table" "azure_advanced" {
  provider_type = "azure"
  table_name    = "cosmos-events-azure"
  hash_key      = "event_id"

  extra_config = {
    "azure_consistency_level" = "Session"
  }
}`,
		},
		{
			Name:        "cache_cluster",
			Category:    "Database",
			Description: "Unified In-Memory Redis Cache Cluster.",
			AWS:         "aws_elasticache_cluster",
			GCP:         "google_redis_instance",
			Azure:       "azurerm_redis_cache",
			HowItWorks:  "The `multicloud_cache_cluster` resource provisions managed in-memory caching clusters across AWS ElastiCache, GCP Memorystore, and Azure Cache for Redis.",
			Attributes:  []string{"`cluster_name` (String, Required) Cache cluster name.", "`engine` (String, Optional) 'redis' or 'memcached'.", "`node_type` (String, Optional) Node tier.", "`num_nodes` (Int64, Optional) Node count."},
			BasicExample: `resource "multicloud_cache_cluster" "basic" {
  provider_type = "gcp"
  cluster_name  = "session-cache"
  engine        = "redis"
  num_nodes     = 2
}`,
			AdvancedExample: `resource "multicloud_cache_cluster" "aws_advanced" {
  provider_type = "aws"
  cluster_name  = "elasticache-redis-aws"
  engine        = "redis"
  node_type     = "cache.t4g.medium"
  num_nodes     = 3

  extra_config = {
    "aws_automatic_failover_enabled" = "true"
  }
}`,
		},
		{
			Name:        "data_warehouse",
			Category:    "Analytics",
			Description: "Unified Data Warehouse Analytical Cluster.",
			AWS:         "aws_redshift_cluster",
			GCP:         "google_bigquery_dataset",
			Azure:       "azurerm_synapse_workspace",
			HowItWorks:  "The `multicloud_data_warehouse` resource provisions petabyte-scale analytical data warehouse clusters across AWS Redshift, GCP BigQuery Datasets, and Azure Synapse Workspaces.",
			Attributes:  []string{"`warehouse_name` (String, Required) Analytical cluster name.", "`node_type` (String, Optional) Node spec.", "`num_nodes` (Int64, Optional) Node count.", "`database_name` (String, Optional) Initial database name."},
			BasicExample: `resource "multicloud_data_warehouse" "basic" {
  provider_type  = "aws"
  warehouse_name = "analytics-dw"
  node_type      = "ra3.4xlarge"
  num_nodes      = 4
}`,
			AdvancedExample: `resource "multicloud_data_warehouse" "gcp_advanced" {
  provider_type  = "gcp"
  warehouse_name = "bigquery_analytics_ds"

  extra_config = {
    "gcp_default_table_expiration_ms" = "3600000"
  }
}`,
		},
		{
			Name:        "search_index",
			Category:    "Analytics",
			Description: "Unified Search Engine Index Domain.",
			AWS:         "aws_opensearch_domain",
			GCP:         "google_discovery_engine_search_engine",
			Azure:       "azurerm_search_service",
			HowItWorks:  "The `multicloud_search_index` resource provisions managed search engine clusters across AWS OpenSearch, GCP Vertex AI Search, and Azure AI Search Services.",
			Attributes:  []string{"`index_name` (String, Required) Search index domain name.", "`instance_type` (String, Optional) Instance spec.", "`instance_count` (Int64, Optional) Node count."},
			BasicExample: `resource "multicloud_search_index" "basic" {
  provider_type  = "aws"
  index_name     = "app-logs-index"
  instance_count = 3
}`,
			AdvancedExample: `resource "multicloud_search_index" "advanced" {
  provider_type  = "aws"
  index_name     = "es-prod-cluster"
  instance_type  = "t3.medium.search"
  instance_count = 5

  extra_config = {
    "aws_dedicated_master_enabled" = "true"
  }
}`,
		},
		{
			Name:        "kubernetes_cluster",
			Category:    "Container",
			Description: "Unified Managed Kubernetes Engine (EKS, GKE, AKS).",
			AWS:         "aws_eks_cluster",
			GCP:         "google_container_cluster",
			Azure:       "azurerm_kubernetes_cluster",
			HowItWorks:  "The `multicloud_kubernetes_cluster` resource provisions managed Kubernetes control planes and node pools across AWS EKS, GCP GKE, and Azure AKS.",
			Attributes:  []string{"`cluster_name` (String, Required) Cluster name.", "`kubernetes_version` (String, Optional) K8s version.", "`node_count` (Int64, Optional) Worker node count.", "`node_instance_type` (String, Optional) Node tier."},
			BasicExample: `resource "multicloud_kubernetes_cluster" "basic" {
  provider_type      = "aws"
  cluster_name       = "prod-eks-cluster"
  kubernetes_version = "1.30"
  node_count         = 6
}`,
			AdvancedExample: `resource "multicloud_kubernetes_cluster" "gcp_advanced" {
  provider_type      = "gcp"
  cluster_name       = "gke-autopilot-cluster"
  kubernetes_version = "1.29"

  extra_config = {
    "gcp_enable_autopilot" = "true"
  }
}`,
		},
		{
			Name:        "container_registry",
			Category:    "Container",
			Description: "Unified Private Container Image Registry.",
			AWS:         "aws_ecr_repository",
			GCP:         "google_artifact_registry_repository",
			Azure:       "azurerm_container_registry",
			HowItWorks:  "The `multicloud_container_registry` resource provisions private OCI container registries across AWS ECR, GCP Artifact Registry, and Azure Container Registry (ACR).",
			Attributes:  []string{"`registry_name` (String, Required) Registry name.", "`image_tag_mutability` (String, Optional) 'MUTABLE' or 'IMMUTABLE'.", "`scan_on_push` (Bool, Optional) Scan on image push."},
			BasicExample: `resource "multicloud_container_registry" "basic" {
  provider_type        = "aws"
  registry_name        = "app-images"
  image_tag_mutability = "IMMUTABLE"
  scan_on_push         = true
}`,
			AdvancedExample: `resource "multicloud_container_registry" "azure_advanced" {
  provider_type        = "azure"
  registry_name        = "acrprodregistry"
  image_tag_mutability = "IMMUTABLE"

  extra_config = {
    "azure_admin_enabled" = "false"
    "azure_sku"           = "Premium"
  }
}`,
		},
		{
			Name:        "security_group",
			Category:    "Security",
			Description: "Unified Firewall Security Group.",
			AWS:         "aws_security_group",
			GCP:         "google_compute_firewall",
			Azure:       "azurerm_network_security_group",
			HowItWorks:  "The `multicloud_security_group` resource provisions virtual firewall rules across AWS Security Groups, GCP Compute Firewalls, and Azure Network Security Groups (NSGs).",
			Attributes:  []string{"`group_name` (String, Required) Security group name.", "`description` (String, Optional) Group description.", "`vpc_id` (String, Optional) Parent VPC ID."},
			BasicExample: `resource "multicloud_security_group" "basic" {
  provider_type = "aws"
  group_name    = "web-sec-group"
  description   = "Allow HTTPS inbound traffic"
}`,
			AdvancedExample: `resource "multicloud_security_group" "gcp_advanced" {
  provider_type = "gcp"
  group_name    = "allow-internal-traffic"
  description   = "GCP Compute internal firewall"

  extra_config = {
    "gcp_target_tags" = "web-node,app-node"
  }
}`,
		},
		{
			Name:        "secret",
			Category:    "Security",
			Description: "Unified Key-Value Secret Vault Store.",
			AWS:         "aws_secretsmanager_secret",
			GCP:         "google_secret_manager_secret",
			Azure:       "azurerm_key_vault_secret",
			HowItWorks:  "The `multicloud_secret` resource provisions encrypted key-value secrets in AWS Secrets Manager, GCP Secret Manager, and Azure Key Vault.",
			Attributes:  []string{"`secret_name` (String, Required) Secret name.", "`description` (String, Optional) Secret description.", "`secret_string` (String, Optional, Sensitive) Secret payload."},
			BasicExample: `resource "multicloud_secret" "basic" {
  provider_type = "gcp"
  secret_name   = "db-password"
  secret_string = var.db_password
}`,
			AdvancedExample: `resource "multicloud_secret" "aws_advanced" {
  provider_type = "aws"
  secret_name   = "third-party-api-key"
  secret_string = var.api_key

  extra_config = {
    "aws_recovery_window_in_days" = "7"
  }
}`,
		},
		{
			Name:        "kms_key",
			Category:    "Security",
			Description: "Unified KMS Encryption Key.",
			AWS:         "aws_kms_key",
			GCP:         "google_kms_crypto_key",
			Azure:       "azurerm_key_vault_key",
			HowItWorks:  "The `multicloud_kms_key` resource provisions Customer-Managed KMS Encryption Keys (CMKs) across AWS KMS, GCP KMS, and Azure Key Vault, managing deletion windows and automated key rotation.",
			Attributes:  []string{"`key_name` (String, Required) Key alias name.", "`description` (String, Optional) Key description.", "`deletion_window_in_days` (Int64, Optional) Deletion window.", "`enable_key_rotation` (Bool, Optional) Enable key rotation."},
			BasicExample: `resource "multicloud_kms_key" "basic" {
  provider_type           = "aws"
  key_name                = "app-kms-key"
  deletion_window_in_days = 30
  enable_key_rotation     = true
}`,
			AdvancedExample: `resource "multicloud_kms_key" "gcp_advanced" {
  provider_type       = "gcp"
  key_name            = "gcp-cmk-key"
  enable_key_rotation = true

  extra_config = {
    "gcp_rotation_period" = "7776000s"
  }
}`,
		},
		{
			Name:        "iam_role",
			Category:    "IAM",
			Description: "Unified IAM Role and Identity Policy.",
			AWS:         "aws_iam_role",
			GCP:         "google_service_account",
			Azure:       "azurerm_user_assigned_identity",
			HowItWorks:  "The `multicloud_iam_role` resource provisions identity roles across AWS IAM Roles, GCP Service Accounts, and Azure Managed Identities.",
			Attributes:  []string{"`role_name` (String, Required) Role name.", "`assume_role_policy` (String, Optional) Trust policy JSON.", "`description` (String, Optional) Role description."},
			BasicExample: `resource "multicloud_iam_role" "basic" {
  provider_type = "aws"
  role_name     = "app-execution-role"
}`,
			AdvancedExample: `resource "multicloud_iam_role" "aws_advanced" {
  provider_type       = "aws"
  role_name           = "ecs-task-execution-role"
  assume_role_policy  = file("${path.module}/policies/trust_policy.json")

  extra_config = {
    "aws_max_session_duration" = "7200"
  }
}`,
		},
		{
			Name:        "dns_zone",
			Category:    "DNS",
			Description: "Unified Managed DNS Zone.",
			AWS:         "aws_route53_zone",
			GCP:         "google_dns_managed_zone",
			Azure:       "azurerm_dns_zone",
			HowItWorks:  "The `multicloud_dns_zone` resource provisions authoritative DNS zones across AWS Route 53, GCP Cloud DNS, and Azure DNS.",
			Attributes:  []string{"`zone_name` (String, Required) DNS zone name.", "`domain_name` (String, Optional) FQDN domain name."},
			BasicExample: `resource "multicloud_dns_zone" "basic" {
  provider_type = "aws"
  zone_name     = "prod-zone"
  domain_name   = "example.com"
}`,
			AdvancedExample: `resource "multicloud_dns_zone" "gcp_advanced" {
  provider_type = "gcp"
  zone_name     = "corp-internal-dns"
  domain_name   = "internal.company.net"

  extra_config = {
    "gcp_visibility" = "private"
  }
}`,
		},
		{
			Name:        "pubsub_topic",
			Category:    "Messaging",
			Description: "Unified Publish/Subscribe Topic.",
			AWS:         "aws_sns_topic",
			GCP:         "google_pubsub_topic",
			Azure:       "azurerm_servicebus_topic",
			HowItWorks:  "The `multicloud_pubsub_topic` resource provisions pub/sub messaging topics across AWS SNS, GCP Pub/Sub, and Azure Service Bus Topics.",
			Attributes:  []string{"`topic_name` (String, Required) Topic name.", "`display_name` (String, Optional) Friendly label."},
			BasicExample: `resource "multicloud_pubsub_topic" "basic" {
  provider_type = "gcp"
  topic_name    = "user-signup-events"
}`,
			AdvancedExample: `resource "multicloud_pubsub_topic" "aws_advanced" {
  provider_type = "aws"
  topic_name    = "payment-alerts-sns"
  display_name  = "Payment Processing Alerts"

  extra_config = {
    "aws_kms_master_key_id" = "alias/aws/sns"
  }
}`,
		},
		{
			Name:        "message_queue",
			Category:    "Messaging",
			Description: "Unified Message Queue.",
			AWS:         "aws_sqs_queue",
			GCP:         "google_pubsub_subscription",
			Azure:       "azurerm_servicebus_queue",
			HowItWorks:  "The `multicloud_message_queue` resource provisions asynchronous message queues across AWS SQS, GCP Pub/Sub Subscriptions, and Azure Service Bus Queues.",
			Attributes:  []string{"`queue_name` (String, Required) Queue name.", "`delay_seconds` (Int64, Optional) Delivery delay.", "`max_message_size` (Int64, Optional) Max size in bytes.", "`message_retention_seconds` (Int64, Optional) Retention seconds."},
			BasicExample: `resource "multicloud_message_queue" "basic" {
  provider_type             = "aws"
  queue_name                = "order-processing-queue"
  delay_seconds             = 0
  message_retention_seconds = 86400
}`,
			AdvancedExample: `resource "multicloud_message_queue" "aws_fifo_advanced" {
  provider_type             = "aws"
  queue_name                = "financial-transactions.fifo"
  message_retention_seconds = 1209600

  extra_config = {
    "aws_fifo_queue"                  = "true"
    "aws_content_based_deduplication" = "true"
  }
}`,
		},
		{
			Name:        "event_bridge",
			Category:    "Messaging",
			Description: "Unified Event Router & Trigger Bus.",
			AWS:         "aws_cloudwatch_event_bus",
			GCP:         "google_eventarc_trigger",
			Azure:       "azurerm_eventgrid_system_topic",
			HowItWorks:  "The `multicloud_event_bridge` resource provisions event routing buses across AWS EventBridge, GCP Eventarc, and Azure Event Grid System Topics.",
			Attributes:  []string{"`bus_name` (String, Required) Event bus router name.", "`event_source` (String, Optional) Event source identifier."},
			BasicExample: `resource "multicloud_event_bridge" "basic" {
  provider_type = "aws"
  bus_name      = "custom-app-eventbus"
}`,
			AdvancedExample: `resource "multicloud_event_bridge" "gcp_advanced" {
  provider_type = "gcp"
  bus_name      = "cloud-storage-trigger"

  extra_config = {
    "gcp_destination_run_service" = "event-processor"
  }
}`,
		},
		{
			Name:        "monitoring_dashboard",
			Category:    "Observability",
			Description: "Unified Cloud Monitoring Dashboard.",
			AWS:         "aws_cloudwatch_dashboard",
			GCP:         "google_monitoring_dashboard",
			Azure:       "azurerm_portal_dashboard",
			HowItWorks:  "The `multicloud_monitoring_dashboard` resource provisions visual metrics dashboards across AWS CloudWatch, GCP Cloud Monitoring, and Azure Portal Dashboards.",
			Attributes:  []string{"`dashboard_name` (String, Required) Dashboard name.", "`dashboard_body` (String, Optional) JSON widget layout."},
			BasicExample: `resource "multicloud_monitoring_dashboard" "basic" {
  provider_type  = "aws"
  dashboard_name = "platform-overview"
}`,
			AdvancedExample: `resource "multicloud_monitoring_dashboard" "azure_advanced" {
  provider_type  = "azure"
  dashboard_name = "k8s-metrics-dashboard"

  extra_config = {
    "azure_dashboard_type" = "shared"
  }
}`,
		},
		{
			Name:        "container_app",
			Category:    "Compute",
			Description: "Unified Serverless Container Application.",
			AWS:         "aws_apprunner_service",
			GCP:         "google_cloud_run_v2_service",
			Azure:       "azurerm_container_app",
			HowItWorks:  "The `multicloud_container_app` resource provisions serverless container workloads across AWS App Runner / ECS Fargate, GCP Cloud Run v2, and Azure Container Apps.",
			Attributes:  []string{"`app_name` (String, Required) App service name.", "`image` (String, Optional) Container image URI.", "`cpu` (String, Optional) CPU spec.", "`memory` (String, Optional) Memory spec.", "`port` (Int64, Optional) Target port."},
			BasicExample: `resource "multicloud_container_app" "basic" {
  provider_type = "gcp"
  app_name      = "api-service"
  image         = "gcr.io/my-project/api:latest"
}`,
			AdvancedExample: `resource "multicloud_container_app" "aws_advanced" {
  provider_type = "aws"
  app_name      = "api-service-aws"
  image         = "public.ecr.aws/my-org/api:v1"

  extra_config = {
    "aws_auto_scaling_min_size" = "2"
  }
}`,
		},
		{
			Name:        "bastion_host",
			Category:    "Security",
			Description: "Unified Managed Bastion Jump Host.",
			AWS:         "aws_ec2_instance_connect_endpoint",
			GCP:         "google_iap_tunnel",
			Azure:       "azurerm_bastion_host",
			HowItWorks:  "The `multicloud_bastion_host` resource provisions managed SSH jump servers and identity-aware proxy endpoints across AWS EC2 Instance Connect, GCP IAP, and Azure Bastion.",
			Attributes:  []string{"`host_name` (String, Required) Bastion host identifier.", "`vpc_id` (String, Optional) Parent VPC ID.", "`subnet_id` (String, Optional) Target Subnet ID."},
			BasicExample: `resource "multicloud_bastion_host" "basic" {
  provider_type = "aws"
  host_name     = "prod-bastion"
}`,
			AdvancedExample: `resource "multicloud_bastion_host" "azure_advanced" {
  provider_type = "azure"
  host_name     = "azure-bastion"

  extra_config = {
    "azure_sku" = "Standard"
  }
}`,
		},
		{
			Name:        "waf_policy",
			Category:    "Security",
			Description: "Unified Web Application Firewall Policy.",
			AWS:         "aws_wafv2_web_acl",
			GCP:         "google_compute_security_policy",
			Azure:       "azurerm_web_application_firewall_policy",
			HowItWorks:  "The `multicloud_waf_policy` resource provisions L7 Web Application Firewall rules and bot management across AWS WAFv2, GCP Cloud Armor, and Azure WAF.",
			Attributes:  []string{"`policy_name` (String, Required) WAF policy name.", "`default_action` (String, Optional) 'allow' or 'block'."},
			BasicExample: `resource "multicloud_waf_policy" "basic" {
  provider_type  = "aws"
  policy_name    = "app-waf-policy"
  default_action = "allow"
}`,
			AdvancedExample: `resource "multicloud_waf_policy" "gcp_advanced" {
  provider_type  = "gcp"
  policy_name    = "cloud-armor-policy"
  default_action = "allow"

  extra_config = {
    "gcp_adaptive_protection" = "enabled"
  }
}`,
		},
		{
			Name:        "vpc_peering",
			Category:    "Network",
			Description: "Unified Virtual Private Network Peering Connection.",
			AWS:         "aws_vpc_peering_connection",
			GCP:         "google_compute_network_peering",
			Azure:       "azurerm_virtual_network_peering",
			HowItWorks:  "The `multicloud_vpc_peering` resource provisions non-transitive VPC and VNet peering connections across AWS VPC Peering, GCP Network Peering, and Azure VNet Peering.",
			Attributes:  []string{"`peering_name` (String, Required) Peering connection name.", "`vpc_id` (String, Optional) Source VPC ID.", "`peer_vpc_id` (String, Optional) Destination VPC ID.", "`peer_region` (String, Optional) Destination VPC region."},
			BasicExample: `resource "multicloud_vpc_peering" "basic" {
  provider_type = "aws"
  peering_name  = "vpc-peering-main"
}`,
			AdvancedExample: `resource "multicloud_vpc_peering" "azure_advanced" {
  provider_type = "azure"
  peering_name  = "vnet-peering-hub-spoke"

  extra_config = {
    "azure_allow_forwarded_traffic" = "true"
  }
}`,
		},
		{
			Name:        "app_config",
			Category:    "Security",
			Description: "Unified Application Configuration Store.",
			AWS:         "aws_ssm_parameter",
			GCP:         "google_runtimeconfig_config",
			Azure:       "azurerm_app_configuration",
			HowItWorks:  "The `multicloud_app_config` resource provisions runtime key-value application configurations across AWS SSM Parameter Store, GCP Runtime Config, and Azure App Configuration.",
			Attributes:  []string{"`config_name` (String, Required) Configuration name.", "`config_key` (String, Optional) Parameter key.", "`config_value` (String, Optional) Parameter value."},
			BasicExample: `resource "multicloud_app_config" "basic" {
  provider_type = "aws"
  config_name   = "db-max-connections"
  config_key    = "/app/db/max_connections"
  config_value  = "100"
}`,
			AdvancedExample: `resource "multicloud_app_config" "gcp_advanced" {
  provider_type = "gcp"
  config_name   = "feature-flags"
  config_key    = "enable_new_ui"
  config_value  = "true"

  extra_config = {
    "gcp_label" = "prod"
  }
}`,
		},
		{
			Name:        "ai_endpoint",
			Category:    "Analytics",
			Description: "Unified AI / Machine Learning Inference Endpoint.",
			AWS:         "aws_sagemaker_endpoint",
			GCP:         "google_vertex_ai_endpoint",
			Azure:       "azurerm_cognitive_account",
			HowItWorks:  "The `multicloud_ai_endpoint` resource provisions real-time inference model deployment endpoints across AWS SageMaker/Bedrock, GCP Vertex AI Endpoints, and Azure OpenAI Service.",
			Attributes:  []string{"`endpoint_name` (String, Required) Inference endpoint name.", "`model_name` (String, Optional) Deployed model identifier.", "`instance_type` (String, Optional) Compute hardware tier."},
			BasicExample: `resource "multicloud_ai_endpoint" "basic" {
  provider_type = "gcp"
  endpoint_name = "llama3-70b-endpoint"
  model_name    = "meta/llama3-70b"
}`,
			AdvancedExample: `resource "multicloud_ai_endpoint" "aws_advanced" {
  provider_type = "aws"
  endpoint_name = "claude-endpoint-aws"
  model_name    = "anthropic.claude-v2"

  extra_config = {
    "aws_instance_count" = "2"
  }
}`,
		},
		{
			Name:        "streaming_cluster",
			Category:    "Messaging",
			Description: "Unified Managed Apache Kafka Streaming Cluster.",
			AWS:         "aws_msk_cluster",
			GCP:         "google_managed_kafka_cluster",
			Azure:       "azurerm_eventhub_namespace",
			HowItWorks:  "The `multicloud_streaming_cluster` resource provisions managed event streaming clusters across AWS MSK, GCP Managed Service for Apache Kafka, and Azure Event Hubs.",
			Attributes:  []string{"`cluster_name` (String, Required) Streaming cluster name.", "`kafka_version` (String, Optional) Kafka engine version.", "`node_count` (Int64, Optional) Broker node count."},
			BasicExample: `resource "multicloud_streaming_cluster" "basic" {
  provider_type = "aws"
  cluster_name  = "events-kafka"
  kafka_version = "3.5.1"
  node_count    = 3
}`,
			AdvancedExample: `resource "multicloud_streaming_cluster" "gcp_advanced" {
  provider_type = "gcp"
  cluster_name  = "kafka-gcp-prod"
  kafka_version = "3.4.0"
  node_count    = 6

  extra_config = {
    "gcp_cpu_per_node" = "4"
  }
}`,
		},
		{
			Name:        "metric_alert",
			Category:    "Observability",
			Description: "Unified Metric Threshold Alarm Rule.",
			AWS:         "aws_cloudwatch_metric_alarm",
			GCP:         "google_monitoring_alert_policy",
			Azure:       "azurerm_monitor_metric_alert",
			HowItWorks:  "The `multicloud_metric_alert` resource provisions metric evaluation rules and threshold alarms across AWS CloudWatch Alarms, GCP Monitoring Alert Policies, and Azure Metric Alerts.",
			Attributes:  []string{"`alert_name` (String, Required) Alert rule name.", "`metric_name` (String, Optional) Target metric name.", "`threshold` (Float64, Optional) Trigger threshold.", "`comparison` (String, Optional) Comparison operator."},
			BasicExample: `resource "multicloud_metric_alert" "basic" {
  provider_type = "aws"
  alert_name    = "high-cpu-alarm"
  metric_name   = "CPUUtilization"
  threshold     = 85.0
  comparison    = "GreaterThanThreshold"
}`,
			AdvancedExample: `resource "multicloud_metric_alert" "azure_advanced" {
  provider_type = "azure"
  alert_name    = "memory-alert"
  metric_name   = "Available Memory Bytes"
  threshold     = 1000000000
  comparison    = "LessThan"

  extra_config = {
    "azure_severity" = "1"
  }
}`,
		},
		{
			Name:        "log_workspace",
			Category:    "Observability",
			Description: "Unified Log Analytics Workspace.",
			AWS:         "aws_cloudwatch_log_group",
			GCP:         "google_logging_project_sink",
			Azure:       "azurerm_log_analytics_workspace",
			HowItWorks:  "The `multicloud_log_workspace` resource provisions log aggregation workspaces and sinks across AWS CloudWatch Log Groups, GCP Logging Sinks, and Azure Log Analytics Workspaces.",
			Attributes:  []string{"`workspace_name` (String, Required) Workspace name.", "`retention_days` (Int64, Optional) Retention period in days."},
			BasicExample: `resource "multicloud_log_workspace" "basic" {
  provider_type  = "aws"
  workspace_name = "app-logs"
  retention_days = 30
}`,
			AdvancedExample: `resource "multicloud_log_workspace" "gcp_advanced" {
  provider_type  = "gcp"
  workspace_name = "gcp-audit-sink"
  retention_days = 365

  extra_config = {
    "gcp_unique_writer_identity" = "true"
  }
}`,
		},
		{
			Name:        "graphql_api",
			Category:    "Network",
			Description: "Unified Managed GraphQL API Endpoint.",
			AWS:         "aws_appsync_graphql_api",
			GCP:         "google_apigee_environment",
			Azure:       "azurerm_api_management_api",
			HowItWorks:  "The `multicloud_graphql_api` resource provisions managed GraphQL gateways across AWS AppSync, GCP Apigee/Data Connect, and Azure API Management GraphQL APIs.",
			Attributes:  []string{"`api_name` (String, Required) GraphQL API name.", "`authentication_type` (String, Optional) Auth provider type.", "`schema_definition` (String, Optional) GraphQL SDL schema string."},
			BasicExample: `resource "multicloud_graphql_api" "basic" {
  provider_type       = "aws"
  api_name            = "product-catalog-api"
  authentication_type = "API_KEY"
}`,
			AdvancedExample: `resource "multicloud_graphql_api" "azure_advanced" {
  provider_type       = "azure"
  api_name            = "graphql-apim"
  authentication_type = "OIDC"

  extra_config = {
    "azure_path" = "graphql"
  }
}`,
		},
		{
			Name:        "dns_record",
			Category:    "DNS",
			Description: "Unified DNS Resource Record Set.",
			AWS:         "aws_route53_record",
			GCP:         "google_dns_record_set",
			Azure:       "azurerm_dns_a_record",
			HowItWorks:  "The `multicloud_dns_record` resource provisions A, AAAA, CNAME, TXT, MX, and NS record sets across AWS Route53, GCP Cloud DNS, and Azure DNS.",
			Attributes:  []string{"`zone_id` (String, Required) Parent DNS zone ID.", "`record_name` (String, Required) Record hostname.", "`record_type` (String, Required) DNS type (A, CNAME, etc.).", "`ttl` (Int64, Optional) Time-To-Live.", "`records` (List[String], Optional) List of target IPs/hostnames."},
			BasicExample: `resource "multicloud_dns_record" "basic" {
  provider_type = "aws"
  zone_id       = multicloud_dns_zone.main.id
  record_name   = "api.example.com"
  record_type   = "A"
  ttl           = 300
  records       = ["192.0.2.1"]
}`,
			AdvancedExample: `resource "multicloud_dns_record" "gcp_advanced" {
  provider_type = "gcp"
  zone_id       = "prod-zone"
  record_name   = "app.example.com"
  record_type   = "CNAME"
  ttl           = 60
  records       = ["lb.example.com"]

  extra_config = {
    "gcp_routing_policy" = "WRR"
  }
}`,
		},
		{
			Name:        "dns_health_check",
			Category:    "DNS",
			Description: "Unified Automated DNS Health Check Monitor.",
			AWS:         "aws_route53_health_check",
			GCP:         "google_monitoring_uptime_check_config",
			Azure:       "azurerm_traffic_manager_endpoint",
			HowItWorks:  "The `multicloud_dns_health_check` resource provisions endpoint monitoring probes across AWS Route53 Health Checks, GCP Uptime Checks, and Azure Traffic Manager Probes.",
			Attributes:  []string{"`check_name` (String, Required) Health check name.", "`type` (String, Required) Probe protocol (HTTP, HTTPS, TCP).", "`fqdn` (String, Optional) Target FQDN.", "`ip_address` (String, Optional) Target IP.", "`port` (Int64, Optional) Port number.", "`resource_path` (String, Optional) HTTP probe URI path.", "`failure_threshold` (Int64, Optional) Failure threshold count."},
			BasicExample: `resource "multicloud_dns_health_check" "basic" {
  provider_type     = "aws"
  check_name        = "api-health"
  type              = "HTTPS"
  fqdn              = "api.example.com"
  port              = 443
  resource_path     = "/healthz"
  failure_threshold = 3
}`,
			AdvancedExample: `resource "multicloud_dns_health_check" "azure_advanced" {
  provider_type     = "azure"
  check_name        = "web-probe"
  type              = "HTTP"
  fqdn              = "web.example.com"
  port              = 80
  failure_threshold = 2

  extra_config = {
    "azure_probe_interval" = "30"
  }
}`,
		},
		{
			Name:        "dns_zone_link",
			Category:    "DNS",
			Description: "Unified Private DNS Network Association.",
			AWS:         "aws_route53_zone_association",
			GCP:         "google_dns_managed_zone",
			Azure:       "azurerm_private_dns_zone_virtual_network_link",
			HowItWorks:  "The `multicloud_dns_zone_link` resource provisions network attachments linking private DNS zones to VPCs/VNets across AWS, GCP, and Azure.",
			Attributes:  []string{"`link_name` (String, Required) Association name.", "`zone_id` (String, Required) Private DNS zone ID.", "`vpc_id` (String, Required) Target VPC/VNet ID.", "`registration_enabled` (Bool, Optional) Auto-register VM hostnames."},
			BasicExample: `resource "multicloud_dns_zone_link" "basic" {
  provider_type = "aws"
  link_name     = "private-link"
  zone_id       = multicloud_dns_zone.private.id
  vpc_id        = multicloud_virtual_network.main.id
}`,
			AdvancedExample: `resource "multicloud_dns_zone_link" "azure_advanced" {
  provider_type        = "azure"
  link_name            = "vnet-link"
  zone_id              = "private-dns-zone-id"
  vpc_id               = "vnet-id"
  registration_enabled = true

  extra_config = {
    "azure_auto_registration" = "true"
  }
}`,
		},
		{
			Name:        "dns_resolver",
			Category:    "DNS",
			Description: "Unified Hybrid Cloud DNS Resolver Endpoint.",
			AWS:         "aws_route53_resolver_endpoint",
			GCP:         "google_dns_policy",
			Azure:       "azurerm_private_dns_resolver",
			HowItWorks:  "The `multicloud_dns_resolver` resource provisions inbound/outbound hybrid DNS forwarding endpoints across AWS Route53 Resolver, GCP DNS Policies, and Azure Private DNS Resolver.",
			Attributes:  []string{"`resolver_name` (String, Required) Resolver name.", "`direction` (String, Required) INBOUND or OUTBOUND.", "`vpc_id` (String, Required) Parent VPC ID.", "`ip_configurations` (List[String], Optional) Subnet/IP list."},
			BasicExample: `resource "multicloud_dns_resolver" "basic" {
  provider_type = "aws"
  resolver_name = "inbound-resolver"
  direction     = "INBOUND"
  vpc_id        = multicloud_virtual_network.main.id
}`,
			AdvancedExample: `resource "multicloud_dns_resolver" "gcp_advanced" {
  provider_type = "gcp"
  resolver_name = "dns-forwarder"
  direction     = "OUTBOUND"
  vpc_id        = "gcp-vpc-id"

  extra_config = {
    "gcp_logging" = "true"
  }
}`,
		},
		{
			Name:        "dnssec",
			Category:    "DNS",
			Description: "Unified DNSSEC Zone Signing Security.",
			AWS:         "aws_route53_key_signing_key",
			GCP:         "google_dns_managed_zone",
			Azure:       "azurerm_dns_zone",
			HowItWorks:  "The `multicloud_dnssec` resource provisions DNSSEC key signing and cryptographic zone authentication across AWS Route53 DNSSEC, GCP Cloud DNSSEC, and Azure DNSSEC.",
			Attributes:  []string{"`zone_id` (String, Required) Target DNS zone ID.", "`state` (String, Required) Signing state (ON/OFF).", "`key_type` (String, Optional) Key algorithm type."},
			BasicExample: `resource "multicloud_dnssec" "basic" {
  provider_type = "aws"
  zone_id       = multicloud_dns_zone.main.id
  state         = "ON"
}`,
			AdvancedExample: `resource "multicloud_dnssec" "gcp_advanced" {
  provider_type = "gcp"
  zone_id       = "pub-zone"
  state         = "ON"
  key_type      = "RSASHA256"

  extra_config = {
    "gcp_ksk_algorithm" = "rsasha256"
  }
}`,
		},
		{
			Name:        "transit_gateway",
			Category:    "Networking",
			Description: "Unified Global Transit Gateway Interconnect Hub.",
			AWS:         "aws_ec2_transit_gateway",
			GCP:         "google_network_connectivity_hub",
			Azure:       "azurerm_virtual_wan",
			HowItWorks:  "The `multicloud_transit_gateway` resource provisions multi-region, multi-VPC transit interconnect hubs across AWS Transit Gateway, GCP Network Connectivity Center, and Azure Virtual WAN.",
			Attributes:  []string{"`gateway_name` (String, Required) Gateway hub name.", "`asn` (Int64, Optional) BGP Autonomous System Number.", "`auto_accept_shared_attachments` (Bool, Optional) Auto accept cross-account attachments."},
			BasicExample: `resource "multicloud_transit_gateway" "basic" {
  provider_type = "aws"
  gateway_name  = "global-hub"
  asn           = 64512
}`,
			AdvancedExample: `resource "multicloud_transit_gateway" "azure_advanced" {
  provider_type = "azure"
  gateway_name  = "vwan-hub"

  extra_config = {
    "azure_vwan_type" = "Standard"
  }
}`,
		},
		{
			Name:        "private_endpoint",
			Category:    "Networking",
			Description: "Unified Private Link Endpoint Attachment.",
			AWS:         "aws_vpc_endpoint",
			GCP:         "google_compute_global_forwarding_rule",
			Azure:       "azurerm_private_endpoint",
			HowItWorks:  "The `multicloud_private_endpoint` resource attaches private endpoint interfaces to VPCs/VNets for secure private service access across AWS, GCP, and Azure.",
			Attributes:  []string{"`endpoint_name` (String, Required) Private endpoint name.", "`vpc_id` (String, Required) Parent VPC/VNet ID.", "`service_name` (String, Required) Target service identifier.", "`subnet_ids` (List[String], Optional) Placement subnet IDs."},
			BasicExample: `resource "multicloud_private_endpoint" "basic" {
  provider_type = "aws"
  endpoint_name = "s3-private-endpoint"
  vpc_id        = multicloud_virtual_network.main.id
  service_name  = "com.amazonaws.us-east-1.s3"
}`,
			AdvancedExample: `resource "multicloud_private_endpoint" "azure_advanced" {
  provider_type = "azure"
  endpoint_name = "kv-private-endpoint"
  vpc_id        = "vnet-id"
  service_name  = "Microsoft.KeyVault"

  extra_config = {
    "azure_private_dns_zone_group" = "default"
  }
}`,
		},
		{
			Name:        "security_center",
			Category:    "Security",
			Description: "Unified Cloud Security Posture & Threat Monitoring Baseline.",
			AWS:         "aws_securityhub_account",
			GCP:         "google_scc_source",
			Azure:       "azurerm_security_center_subscription_pricing",
			HowItWorks:  "The `multicloud_security_center` resource enables unified security posture monitoring, compliance auditing, and threat detection across AWS Security Hub, GCP Security Command Center, and Azure Microsoft Defender for Cloud.",
			Attributes:  []string{"`center_name` (String, Required) Security posture instance name.", "`tier` (String, Optional) Monitoring plan tier (STANDARD/ADVANCED).", "`enable_auto_pruning` (Bool, Optional) Auto-prune resolved security findings."},
			BasicExample: `resource "multicloud_security_center" "basic" {
  provider_type = "aws"
  center_name   = "default-security-center"
  tier          = "STANDARD"
}`,
			AdvancedExample: `resource "multicloud_security_center" "gcp_advanced" {
  provider_type = "gcp"
  center_name   = "org-scc"
  tier          = "ADVANCED"

  extra_config = {
    "gcp_scc_mode" = "PREMIUM"
  }
}`,
		},
		{
			Name:        "kms_policy",
			Category:    "Security",
			Description: "Unified KMS Key Access Policy & Grant Management.",
			AWS:         "aws_kms_key_policy",
			GCP:         "google_kms_crypto_key_iam_binding",
			Azure:       "azurerm_key_vault_access_policy",
			HowItWorks:  "The `multicloud_kms_policy` resource provisions cryptographic key access policies, grant permissions, and IAM key bindings across AWS KMS, GCP KMS, and Azure Key Vault.",
			Attributes:  []string{"`policy_name` (String, Required) Policy identifier.", "`key_id` (String, Required) Target KMS Key ID.", "`policy_json` (String, Required) IAM/KMS policy document JSON."},
			BasicExample: `resource "multicloud_kms_policy" "basic" {
  provider_type = "aws"
  policy_name   = "key-access-policy"
  key_id        = multicloud_kms_key.app_key.id
  policy_json   = jsonencode({ Version = "2012-10-17", Statement = [] })
}`,
			AdvancedExample: `resource "multicloud_kms_policy" "azure_advanced" {
  provider_type = "azure"
  policy_name   = "kv-policy"
  key_id        = "kv-key-id"
  policy_json   = jsonencode({ key_permissions = ["Get", "List", "Encrypt", "Decrypt"] })

  extra_config = {
    "azure_tenant_id" = "00000000-0000-0000-0000-000000000000"
  }
}`,
		},
		{
			Name:        "data_pipeline",
			Category:    "Analytics",
			Description: "Unified ETL & Batch Data Processing Pipeline.",
			AWS:         "aws_glue_crawler",
			GCP:         "google_dataflow_job",
			Azure:       "azurerm_data_factory_pipeline",
			HowItWorks:  "The `multicloud_data_pipeline` resource provisions data extraction, transformation, and batch analytics processing jobs across AWS Glue/EMR, GCP Dataflow/Dataproc, and Azure Data Factory.",
			Attributes:  []string{"`pipeline_name` (String, Required) Pipeline job name.", "`engine` (String, Optional) Processing engine (SPARK, FLINK, GLUE).", "`max_workers` (Int64, Optional) Maximum worker node count."},
			BasicExample: `resource "multicloud_data_pipeline" "basic" {
  provider_type = "aws"
  pipeline_name = "daily-etl-pipeline"
  engine        = "GLUE"
  max_workers   = 10
}`,
			AdvancedExample: `resource "multicloud_data_pipeline" "gcp_advanced" {
  provider_type = "gcp"
  pipeline_name = "streaming-dataflow"
  engine        = "FLINK"
  max_workers   = 20

  extra_config = {
    "gcp_temp_location" = "gs://my-bucket/tmp"
  }
}`,
		},
		{
			Name:        "feature_store",
			Category:    "Analytics",
			Description: "Unified MLOps Machine Learning Feature Store.",
			AWS:         "aws_sagemaker_feature_group",
			GCP:         "google_vertex_ai_featurestore",
			Azure:       "azurerm_machine_learning_workspace",
			HowItWorks:  "The `multicloud_feature_store` resource provisions centralized MLOps machine learning feature catalogs and low-latency online feature serving across AWS SageMaker Feature Store, GCP Vertex AI Featurestore, and Azure Machine Learning Workspace.",
			Attributes:  []string{"`store_name` (String, Required) Feature store catalog name.", "`online_store_enabled` (Bool, Optional) Enable real-time low-latency online serving."},
			BasicExample: `resource "multicloud_feature_store" "basic" {
  provider_type        = "aws"
  store_name           = "customer-churn-features"
  online_store_enabled = true
}`,
			AdvancedExample: `resource "multicloud_feature_store" "gcp_advanced" {
  provider_type        = "gcp"
  store_name           = "recommendation-features"
  online_store_enabled = true

  extra_config = {
    "gcp_fixed_node_count" = "2"
  }
}`,
		},
		{
			Name:        "edge_function",
			Category:    "Compute",
			Description: "Unified Edge PoP Serverless Code Execution.",
			AWS:         "aws_cloudfront_function",
			GCP:         "google_cloudfunctions_function",
			Azure:       "azurerm_frontdoor_rules_engine",
			HowItWorks:  "The `multicloud_edge_function` resource executes ultra-low-latency serverless code at CDN Points of Presence (PoPs) across AWS CloudFront Functions / Lambda@Edge, GCP Cloud Functions Edge, and Azure Front Door Rules Engine.",
			Attributes:  []string{"`function_name` (String, Required) Edge function name.", "`runtime` (String, Optional) Execution runtime (js-1.0, nodejs20).", "`code_content` (String, Required) Edge function source code."},
			BasicExample: `resource "multicloud_edge_function" "basic" {
  provider_type = "aws"
  function_name = "url-rewrite"
  runtime       = "cloudfront-js-1.0"
  code_content  = "function handler(event) { return event.request; }"
}`,
			AdvancedExample: `resource "multicloud_edge_function" "azure_advanced" {
  provider_type = "azure"
  function_name = "header-auth"
  code_content  = "module.exports = async function (context, req) { return { status: 200 }; };"

  extra_config = {
    "azure_edge_rule_set" = "security-rules"
  }
}`,
		},
		{
			Name:        "global_anycast_ip",
			Category:    "Networking",
			Description: "Unified Global Anycast IP Address & Accelerator Endpoint.",
			AWS:         "aws_globalaccelerator_accelerator",
			GCP:         "google_compute_global_address",
			Azure:       "azurerm_traffic_manager_profile",
			HowItWorks:  "The `multicloud_global_anycast_ip` resource provisions global anycast IP routing and low-latency network acceleration across AWS Global Accelerator, GCP Global External Static IP, and Azure Traffic Manager.",
			Attributes:  []string{"`name` (String, Required) Anycast IP resource name.", "`ip_address_type` (String, Optional) Protocol version ('IPV4' or 'IPV6')."},
			BasicExample: `resource "multicloud_global_anycast_ip" "basic" {
  provider_type   = "aws"
  name            = "global-accelerator-ip"
  ip_address_type = "IPV4"
}`,
			AdvancedExample: `resource "multicloud_global_anycast_ip" "gcp_advanced" {
  provider_type   = "gcp"
  name            = "global-static-ip"
  ip_address_type = "IPV4"

  extra_config = {
    "gcp_network_tier" = "PREMIUM"
  }
}`,
		},
		{
			Name:        "custom_machine_type",
			Category:    "Compute",
			Description: "Unified Custom vCPU & Memory Machine Type Allocation.",
			AWS:         "aws_launch_template",
			GCP:         "google_compute_instance (custom-vCPU-RAM)",
			Azure:       "azurerm_linux_virtual_machine",
			HowItWorks:  "The `multicloud_custom_machine_type` resource provisions customized vCPU and RAM hardware allocations (e.g. custom-4-16384) across GCP Custom Machine Types, AWS EC2 Launch Templates, and Azure Custom VM sizes.",
			Attributes:  []string{"`name` (String, Required) Custom machine name.", "`vcpus` (Int64, Required) Custom vCPU core count.", "`memory_mb` (Int64, Required) Custom RAM memory in megabytes."},
			BasicExample: `resource "multicloud_custom_machine_type" "basic" {
  provider_type = "gcp"
  name          = "custom-workload"
  vcpus         = 4
  memory_mb     = 16384
}`,
			AdvancedExample: `resource "multicloud_custom_machine_type" "aws_advanced" {
  provider_type = "aws"
  name          = "custom-ec2-spec"
  vcpus         = 8
  memory_mb     = 32768

  extra_config = {
    "aws_ebs_optimized" = "true"
  }
}`,
		},
		{
			Name:        "storage_inventory_report",
			Category:    "Storage",
			Description: "Unified Storage Bucket Inventory & Audit Policy.",
			AWS:         "aws_s3_bucket_inventory",
			GCP:         "google_storage_inventory_report_config",
			Azure:       "azurerm_storage_blob_inventory_policy",
			HowItWorks:  "The `multicloud_storage_inventory_report` resource configures automated object storage auditing and inventory file generation across AWS S3 Bucket Inventory, GCP Cloud Storage Inventory Reports, and Azure Blob Storage Inventory.",
			Attributes:  []string{"`name` (String, Required) Report configuration name.", "`bucket_name` (String, Required) Target bucket to audit.", "`destination_bucket` (String, Required) Destination report delivery bucket.", "`format` (String, Optional) Report format ('CSV', 'PARQUET', or 'ORC').", "`schedule_frequency` (String, Optional) Frequency ('DAILY' or 'WEEKLY')."},
			BasicExample: `resource "multicloud_storage_inventory_report" "basic" {
  provider_type      = "aws"
  name               = "s3-daily-audit"
  bucket_name        = "prod-data-bucket"
  destination_bucket = "prod-inventory-reports"
  format             = "CSV"
  schedule_frequency = "DAILY"
}`,
			AdvancedExample: `resource "multicloud_storage_inventory_report" "gcp_advanced" {
  provider_type      = "gcp"
  name               = "gcs-weekly-inventory"
  bucket_name        = "company-analytics"
  destination_bucket = "company-audit-logs"
  format             = "PARQUET"
  schedule_frequency = "WEEKLY"

  extra_config = {
    "gcp_include_prefixes" = "logs/"
  }
}`,
		},
		{
			Name:        "workload_identity_pool",
			Category:    "IAM & Identity",
			Description: "Unified Workload Identity Federation Pool.",
			AWS:         "aws_iam_openid_connect_provider",
			GCP:         "google_iam_workload_identity_pool",
			Azure:       "azurerm_federated_identity_credential",
			HowItWorks:  "The `multicloud_workload_identity_pool` resource configures keyless OIDC identity federation pools across GCP Workload Identity Pools, AWS IAM OIDC Providers, and Azure Entra ID Federated Credentials.",
			Attributes:  []string{"`pool_name` (String, Required) Workload identity pool name.", "`issuer_url` (String, Required) OIDC issuer URL.", "`allowed_audiences` (List, Optional) Allowed audience client IDs.", "`description` (String, Optional) Pool description.", "`disabled` (Bool, Optional) Disable pool state."},
			BasicExample: `resource "multicloud_workload_identity_pool" "basic" {
  provider_type = "gcp"
  pool_name     = "github-actions-pool"
  issuer_url    = "https://token.actions.githubusercontent.com"
}`,
			AdvancedExample: `resource "multicloud_workload_identity_pool" "aws_advanced" {
  provider_type     = "aws"
  pool_name         = "gitlab-ci-oidc"
  issuer_url        = "https://gitlab.com"
  allowed_audiences = ["https://gitlab.com"]

  extra_config = {
    "aws_thumbprint_list" = "9e99a48a9960b14926bb7f3b02e22da2b0ab7280"
  }
}`,
		},
		{
			Name:        "storage_transfer_job",
			Category:    "Storage",
			Description: "Unified Cross-Cloud Storage Transfer Job.",
			AWS:         "aws_datasync_task",
			GCP:         "google_storage_transfer_job",
			Azure:       "azurerm_storage_sync",
			HowItWorks:  "The `multicloud_storage_transfer_job` resource provisions batch object migration and data sync jobs across GCP Storage Transfer Service Jobs, AWS DataSync Tasks, and Azure Storage Sync.",
			Attributes:  []string{"`job_name` (String, Required) Data transfer job name.", "`source_bucket` (String, Required) Source bucket name or URL.", "`destination_bucket` (String, Required) Destination bucket name or URL.", "`schedule_start_time` (String, Optional) ISO-8601 schedule start time.", "`overwrite_objects` (Bool, Optional) Overwrite destination objects."},
			BasicExample: `resource "multicloud_storage_transfer_job" "basic" {
  provider_type      = "gcp"
  job_name           = "aws-to-gcp-sync"
  source_bucket      = "my-aws-s3-bucket"
  destination_bucket = "my-gcp-gcs-bucket"
  overwrite_objects  = true
}`,
			AdvancedExample: `resource "multicloud_storage_transfer_job" "aws_advanced" {
  provider_type      = "aws"
  job_name           = "datasync-s3-backup"
  source_bucket      = "prod-data"
  destination_bucket = "dr-backup"
  schedule_start_time= "2026-08-01T00:00:00Z"

  extra_config = {
    "aws_verify_mode" = "POINT_IN_TIME_CONSISTENT"
  }
}`,
		},
		{
			Name:        "block_volume",
			Category:    "Storage",
			Description: "Unified Block Storage Volume supporting AWS EBS, GCP Persistent Disk, and Azure Managed Disk.",
			AWS:         "aws_ebs_volume",
			GCP:         "google_compute_disk",
			Azure:       "azurerm_managed_disk",
			HowItWorks:  "The `multicloud_block_volume` resource provisions persistent block storage volumes across AWS EBS (`gp3`/`io2`), GCP Persistent Disk (`pd-ssd`), and Azure Managed Disks (`Premium_LRS`).",
			Attributes:  []string{"`volume_name` (String, Required) Name of the block storage volume.", "`size_gb` (Int64, Required) Volume capacity in gigabytes (GB).", "`volume_type` (String, Optional) Storage performance tier ('ssd', 'hdd', 'nvme').", "`iops` (Int64, Optional) Provisioned IOPS.", "`encryption_enabled` (Bool, Optional) Enable disk encryption at rest."},
			BasicExample: `resource "multicloud_block_volume" "basic" {
  provider_type      = "aws"
  volume_name        = "app-data-volume"
  size_gb            = 100
  encryption_enabled = true
}`,
			AdvancedExample: `resource "multicloud_block_volume" "gcp_advanced" {
  provider_type      = "gcp"
  volume_name        = "db-nvme-disk"
  size_gb            = 500
  volume_type        = "ssd"
  iops               = 15000
  encryption_enabled = true

  extra_config = {
    "gcp_physical_block_size_bytes" = "4096"
  }
}`,
		},
		{
			Name:        "shared_filesystem",
			Category:    "Storage",
			Description: "Unified Shared Network Filesystem supporting AWS EFS, GCP Cloud Filestore, and Azure Files.",
			AWS:         "aws_efs_file_system",
			GCP:         "google_filestore_instance",
			Azure:       "azurerm_storage_share",
			HowItWorks:  "The `multicloud_shared_filesystem` resource provisions elastic NFSv4 and SMB network file shares across AWS Elastic File System (EFS), GCP Cloud Filestore, and Azure Files.",
			Attributes:  []string{"`filesystem_name` (String, Required) Name of the shared network filesystem.", "`protocol` (String, Optional) Network file sharing protocol ('NFSv4' or 'SMB').", "`performance_mode` (String, Optional) Throughput mode ('generalPurpose' or 'maxIO').", "`encryption_enabled` (Bool, Optional) Enable encryption at rest."},
			BasicExample: `resource "multicloud_shared_filesystem" "basic" {
  provider_type      = "aws"
  filesystem_name    = "shared-assets-efs"
  protocol           = "NFSv4"
  encryption_enabled = true
}`,
			AdvancedExample: `resource "multicloud_shared_filesystem" "gcp_advanced" {
  provider_type      = "gcp"
  filesystem_name    = "filestore-ml-training"
  performance_mode   = "maxIO"
  encryption_enabled = true

  extra_config = {
    "gcp_tier" = "ENTERPRISE"
  }
}`,
		},
		{
			Name:        "tls_certificate",
			Category:    "Security",
			Description: "Unified Managed SSL/TLS Certificate supporting AWS ACM, GCP Certificate Manager, and Azure Key Vault Certificates.",
			AWS:         "aws_acm_certificate",
			GCP:         "google_certificate_manager_certificate",
			Azure:       "azurerm_key_vault_certificate",
			HowItWorks:  "The `multicloud_tls_certificate` resource provisions and auto-renews managed X.509 SSL/TLS certificates across AWS Certificate Manager (ACM), GCP Certificate Manager, and Azure Key Vault Certificates.",
			Attributes:  []string{"`cert_name` (String, Required) Identifier name of the managed TLS certificate.", "`domain_name` (String, Required) Primary FQDN domain name.", "`validation_method` (String, Optional) Domain validation method ('DNS' or 'EMAIL').", "`auto_renew` (Bool, Optional) Enable automated certificate renewal."},
			BasicExample: `resource "multicloud_tls_certificate" "basic" {
  provider_type     = "aws"
  cert_name         = "prod-api-cert"
  domain_name       = "api.example.com"
  validation_method = "DNS"
}`,
			AdvancedExample: `resource "multicloud_tls_certificate" "gcp_advanced" {
  provider_type     = "gcp"
  cert_name         = "global-ingress-cert"
  domain_name       = "app.example.com"
  validation_method = "DNS"
  auto_renew        = true

  extra_config = {
    "gcp_scope" = "EDGE_CACHE"
  }
}`,
		},
		{
			Name:        "workflow",
			Category:    "Compute",
			Description: "Unified Serverless Workflow Orchestration supporting AWS Step Functions, GCP Workflows, and Azure Logic Apps.",
			AWS:         "aws_sfn_state_machine",
			GCP:         "google_workflows_workflow",
			Azure:       "azurerm_logic_app_workflow",
			HowItWorks:  "The `multicloud_workflow` resource deploys stateful serverless workflow state machines across AWS Step Functions, GCP Workflows, and Azure Logic Apps.",
			Attributes:  []string{"`workflow_name` (String, Required) Name of the serverless workflow.", "`definition` (String, Required) Workflow state machine definition (JSON or YAML).", "`workflow_type` (String, Optional) Execution mode ('STANDARD' or 'EXPRESS')."},
			BasicExample: `resource "multicloud_workflow" "basic" {
  provider_type = "aws"
  workflow_name = "order-fulfillment-sfn"
  definition    = "{\"StartAt\":\"ProcessOrder\",\"States\":{\"ProcessOrder\":{\"Type\":\"Pass\",\"End\":true}}}"
}`,
			AdvancedExample: `resource "multicloud_workflow" "gcp_advanced" {
  provider_type = "gcp"
  workflow_name = "etl-orchestrator"
  workflow_type = "STANDARD"
  definition    = "main:\n  steps:\n    - init:\n        return: 'ok'"

  extra_config = {
    "gcp_call_log_level" = "LOG_ERRORS_ONLY"
  }
}`,
		},
		{
			Name:        "batch_compute",
			Category:    "Compute",
			Description: "Unified Batch Compute Environment supporting AWS Batch, GCP Cloud Batch, and Azure Batch Pools.",
			AWS:         "aws_batch_compute_environment",
			GCP:         "google_batch_job",
			Azure:       "azurerm_batch_pool",
			HowItWorks:  "The `multicloud_batch_compute` resource provisions managed high-performance computing (HPC) and batch job execution pools across AWS Batch, GCP Cloud Batch, and Azure Batch.",
			Attributes:  []string{"`environment_name` (String, Required) Name of the batch compute environment.", "`max_vcpus` (Int64, Required) Maximum vCPU capacity.", "`compute_type` (String, Optional) Provisioning model ('EC2', 'FARGATE', 'SPOT')."},
			BasicExample: `resource "multicloud_batch_compute" "basic" {
  provider_type    = "aws"
  environment_name = "genomics-batch-pool"
  max_vcpus        = 256
}`,
			AdvancedExample: `resource "multicloud_batch_compute" "azure_advanced" {
  provider_type    = "azure"
  environment_name = "rendering-spot-pool"
  max_vcpus        = 512
  compute_type     = "SPOT"

  extra_config = {
    "azure_inter_node_communication" = "Enabled"
  }
}`,
		},
		{
			Name:        "backup_vault",
			Category:    "Disaster Recovery",
			Description: "Unified Disaster Recovery Backup Vault supporting AWS Backup, GCP Backup & DR, and Azure Data Protection Backup Vault.",
			AWS:         "aws_backup_vault",
			GCP:         "google_backup_dr_backup_vault",
			Azure:       "azurerm_data_protection_backup_vault",
			HowItWorks:  "The `multicloud_backup_vault` resource provisions encrypted, optionally WORM-locked backup vaults across AWS Backup, GCP Backup & DR Service, and Azure Data Protection.",
			Attributes:  []string{"`vault_name` (String, Required) Name of the backup vault.", "`retention_days` (Int64, Optional) Recovery point retention in days.", "`immutable_lock` (Bool, Optional) Enable WORM immutable lock.", "`encryption_enabled` (Bool, Optional) Enable KMS encryption."},
			BasicExample: `resource "multicloud_backup_vault" "basic" {
  provider_type      = "aws"
  vault_name         = "prod-compliance-vault"
  retention_days     = 90
  encryption_enabled = true
}`,
			AdvancedExample: `resource "multicloud_backup_vault" "gcp_advanced" {
  provider_type      = "gcp"
  vault_name         = "immutable-dr-vault"
  retention_days     = 365
  immutable_lock     = true
  encryption_enabled = true

  extra_config = {
    "gcp_force_update" = "true"
  }
}`,
		},
		{
			Name:        "distributed_tracing",
			Category:    "Observability",
			Description: "Unified Distributed Tracing & APM supporting AWS X-Ray, GCP Cloud Trace, and Azure Application Insights.",
			AWS:         "aws_xray_sampling_rule",
			GCP:         "google_cloud_trace_config",
			Azure:       "azurerm_application_insights",
			HowItWorks:  "The `multicloud_distributed_tracing` resource configures end-to-end distributed request tracing and sampling policies across AWS X-Ray, GCP Cloud Trace, and Azure Application Insights.",
			Attributes:  []string{"`tracing_name` (String, Required) Name of the tracing rule or APM workspace.", "`sampling_rate` (Float64, Optional) Trace sampling ratio (0.0 to 1.0).", "`retention_days` (Int64, Optional) Span retention duration in days."},
			BasicExample: `resource "multicloud_distributed_tracing" "basic" {
  provider_type = "aws"
  tracing_name  = "checkout-xray-sampling"
  sampling_rate = 0.10
}`,
			AdvancedExample: `resource "multicloud_distributed_tracing" "azure_advanced" {
  provider_type  = "azure"
  tracing_name   = "prod-app-insights"
  sampling_rate  = 0.25
  retention_days = 90

  extra_config = {
    "azure_application_type" = "web"
  }
}`,
		},
		{
			Name:        "budget_alert",
			Category:    "FinOps",
			Description: "Unified FinOps Cost Budget & Alert Policy supporting AWS Budgets, GCP Billing Budgets, and Azure Consumption Budgets.",
			AWS:         "aws_budgets_budget",
			GCP:         "google_billing_budget",
			Azure:       "azurerm_consumption_budget_subscription",
			HowItWorks:  "The `multicloud_budget_alert` resource configures monthly spend limits and automated threshold notifications across AWS Budgets, GCP Cloud Billing Budgets, and Azure Consumption Budgets.",
			Attributes:  []string{"`budget_name` (String, Required) Name of the monthly cost budget.", "`monthly_limit_usd` (Float64, Required) Monthly spend limit in USD.", "`alert_threshold_pct` (Int64, Optional) Alert threshold percentage.", "`notification_email` (String, Optional) Email recipient for budget alerts."},
			BasicExample: `resource "multicloud_budget_alert" "basic" {
  provider_type       = "aws"
  budget_name         = "platform-monthly-budget"
  monthly_limit_usd   = 5000.00
  alert_threshold_pct = 80
}`,
			AdvancedExample: `resource "multicloud_budget_alert" "gcp_advanced" {
  provider_type       = "gcp"
  budget_name         = "ai-cluster-spend-cap"
  monthly_limit_usd   = 12000.00
  alert_threshold_pct = 90
  notification_email  = "finops@example.com"

  extra_config = {
    "gcp_credit_types_treatment" = "INCLUDE_ALL_CREDITS"
  }
}`,
		},
		{
			Name:        "vector_index",
			Category:    "Analytics",
			Description: "Unified AI Vector Database Index supporting AWS OpenSearch Vector Engine, GCP Vertex AI Vector Search, and Azure AI Search.",
			AWS:         "aws_opensearchserverless_collection",
			GCP:         "google_vertex_ai_index",
			Azure:       "azurerm_search_service",
			HowItWorks:  "The `multicloud_vector_index` resource provisions high-dimensional vector similarity search indexes for RAG and LLM embeddings across AWS OpenSearch Vector Engine, GCP Vertex AI Vector Search, and Azure AI Search.",
			Attributes:  []string{"`index_name` (String, Required) Name of the vector search index.", "`dimensions` (Int64, Required) Vector embedding dimensionality (e.g., 768, 1536).", "`distance_metric` (String, Optional) Similarity metric ('COSINE', 'DOT_PRODUCT', 'EUCLIDEAN')."},
			BasicExample: `resource "multicloud_vector_index" "basic" {
  provider_type   = "gcp"
  index_name      = "rag-embeddings-index"
  dimensions      = 1536
  distance_metric = "COSINE"
}`,
			AdvancedExample: `resource "multicloud_vector_index" "aws_advanced" {
  provider_type   = "aws"
  index_name      = "knowledge-base-vectors"
  dimensions      = 3072
  distance_metric = "DOT_PRODUCT"

  extra_config = {
    "aws_standby_replicas" = "ENABLED"
  }
}`,
		},
		{
			Name:        "service_mesh",
			Category:    "Networking",
			Description: "Unified Service Mesh Control Plane supporting AWS App Mesh, GCP Cloud Service Mesh, and Azure Kubernetes Fleet Service Mesh.",
			AWS:         "aws_appmesh_mesh",
			GCP:         "google_network_services_mesh",
			Azure:       "azurerm_kubernetes_fleet_manager",
			HowItWorks:  "The `multicloud_service_mesh` resource provisions zero-trust L7 service mesh control planes with mTLS and egress filtering across AWS App Mesh, GCP Cloud Service Mesh, and Azure Fleet Service Mesh.",
			Attributes:  []string{"`mesh_name` (String, Required) Name of the service mesh control plane.", "`mtls_mode` (String, Optional) Mutual TLS policy ('STRICT' or 'PERMISSIVE').", "`egress_filter` (String, Optional) Outbound traffic filter ('ALLOW_ALL' or 'DROP_ALL')."},
			BasicExample: `resource "multicloud_service_mesh" "basic" {
  provider_type = "aws"
  mesh_name     = "prod-microservices-mesh"
  mtls_mode     = "STRICT"
}`,
			AdvancedExample: `resource "multicloud_service_mesh" "gcp_advanced" {
  provider_type = "gcp"
  mesh_name     = "global-zero-trust-mesh"
  mtls_mode     = "STRICT"
  egress_filter = "DROP_ALL"

  extra_config = {
    "gcp_interception_port" = "15001"
  }
}`,
		},
		{
			Name:        "iam_policy_binding",
			Category:    "IAM & Identity",
			Description: "Unified IAM Policy Binding supporting AWS IAM Role Policy Attachments, GCP IAM Member Bindings, and Azure Role Assignments.",
			AWS:         "aws_iam_role_policy_attachment",
			GCP:         "google_project_iam_member",
			Azure:       "azurerm_role_assignment",
			HowItWorks:  "The `multicloud_iam_policy_binding` resource attaches least-privilege roles and optional conditional access expressions to cloud identities across AWS IAM, GCP IAM, and Azure RBAC.",
			Attributes:  []string{"`binding_name` (String, Required) Unique identifier name for the binding.", "`principal` (String, Required) Identity principal (role ARN, service account email, or managed identity ID).", "`role_id` (String, Required) Policy ARN, IAM role name, or Azure role definition ID.", "`scope` (String, Optional) Target resource, project, or subscription scope.", "`condition_expression` (String, Optional) Conditional access expression."},
			BasicExample: `resource "multicloud_iam_policy_binding" "basic" {
  provider_type = "aws"
  binding_name  = "app-storage-reader"
  principal     = "arn:aws:iam::123456789012:role/app-role"
  role_id       = "arn:aws:iam::aws:policy/AmazonS3ReadOnlyAccess"
}`,
			AdvancedExample: `resource "multicloud_iam_policy_binding" "gcp_advanced" {
  provider_type        = "gcp"
  binding_name         = "scoped-bucket-viewer"
  principal            = "serviceAccount:app@my-proj.iam.gserviceaccount.com"
  role_id              = "roles/storage.objectViewer"
  scope                = "projects/my-proj"
  condition_expression = "resource.name.startsWith('projects/_/buckets/prod-')"
}`,
		},
		{
			Name:        "audit_trail",
			Category:    "Security",
			Description: "Unified Cloud Audit Trail supporting AWS CloudTrail, GCP Cloud Audit Log Sinks, and Azure Monitor Diagnostic Settings.",
			AWS:         "aws_cloudtrail",
			GCP:         "google_logging_project_sink",
			Azure:       "azurerm_monitor_diagnostic_setting",
			HowItWorks:  "The `multicloud_audit_trail` resource provisions centralized, KMS-encrypted control-plane and data-plane audit trails across AWS CloudTrail, GCP Audit Sinks, and Azure Monitor.",
			Attributes:  []string{"`trail_name` (String, Required) Audit trail identifier.", "`destination_bucket` (String, Required) Target storage bucket or workspace URI.", "`include_global_events` (Bool, Optional) Capture global IAM/billing events.", "`retention_days` (Int64, Optional) Log retention window in days.", "`encryption_enabled` (Bool, Optional) Enable KMS encryption at rest."},
			BasicExample: `resource "multicloud_audit_trail" "basic" {
  provider_type         = "aws"
  trail_name            = "org-security-trail"
  destination_bucket    = "s3://company-audit-logs"
  include_global_events = true
  encryption_enabled    = true
}`,
			AdvancedExample: `resource "multicloud_audit_trail" "azure_advanced" {
  provider_type      = "azure"
  trail_name         = "subscription-audit-trail"
  destination_bucket = "/subscriptions/00000000/resourceGroups/sec-rg/providers/Microsoft.Storage/storageAccounts/auditstg"
  retention_days     = 365
  encryption_enabled = true
}`,
		},
		{
			Name:        "ddos_protection",
			Category:    "Security",
			Description: "Unified DDoS Protection Plan supporting AWS Shield Advanced, GCP Cloud Armor Managed Protection, and Azure DDoS Network Protection.",
			AWS:         "aws_shield_protection",
			GCP:         "google_compute_security_policy",
			Azure:       "azurerm_network_ddos_protection_plan",
			HowItWorks:  "The `multicloud_ddos_protection` resource enables always-on volumetric and Layer 7 DDoS mitigation for internet-facing workloads across AWS Shield, GCP Cloud Armor, and Azure DDoS Protection.",
			Attributes:  []string{"`plan_name` (String, Required) DDoS protection plan identifier.", "`target_resource_id` (String, Optional) Target VPC, load balancer, or public IP ID.", "`protection_tier` (String, Optional) Protection tier ('standard' or 'advanced').", "`auto_mitigation` (Bool, Optional) Enable automated mitigation."},
			BasicExample: `resource "multicloud_ddos_protection" "basic" {
  provider_type   = "aws"
  plan_name       = "prod-edge-shield"
  protection_tier = "advanced"
  auto_mitigation = true
}`,
			AdvancedExample: `resource "multicloud_ddos_protection" "azure_advanced" {
  provider_type      = "azure"
  plan_name          = "vnet-ddos-plan"
  target_resource_id = "/subscriptions/00000000/resourceGroups/net-rg/providers/Microsoft.Network/virtualNetworks/prod-vnet"
  protection_tier    = "advanced"
  auto_mitigation    = true
}`,
		},
		{
			Name:        "private_ca",
			Category:    "Security",
			Description: "Unified Private Certificate Authority supporting AWS Private CA, GCP Certificate Authority Service, and Azure Key Vault Managed HSM CA.",
			AWS:         "aws_acmpca_certificate_authority",
			GCP:         "google_privateca_certificate_authority",
			Azure:       "Key Vault Managed HSM CA",
			HowItWorks:  "The `multicloud_private_ca` resource provisions managed internal X.509 certificate authorities for mTLS, workload identity, and internal PKI across AWS, GCP, and Azure.",
			Attributes:  []string{"`ca_name` (String, Required) Private CA identifier.", "`common_name` (String, Required) X.509 Common Name (CN).", "`key_algorithm` (String, Optional) Key algorithm ('RSA_2048', 'EC_P256', 'EC_P384').", "`validity_days` (Int64, Optional) Certificate lifetime in days.", "`ca_type` (String, Optional) 'ROOT' or 'SUBORDINATE'."},
			BasicExample: `resource "multicloud_private_ca" "basic" {
  provider_type = "gcp"
  ca_name       = "internal-mesh-ca"
  common_name   = "internal.example.com"
  key_algorithm = "EC_P256"
  ca_type       = "SUBORDINATE"
}`,
			AdvancedExample: `resource "multicloud_private_ca" "aws_advanced" {
  provider_type = "aws"
  ca_name       = "corp-root-ca"
  common_name   = "Corp Root CA"
  key_algorithm = "EC_P384"
  validity_days = 3650
  ca_type       = "ROOT"
}`,
		},
		{
			Name:        "org_policy",
			Category:    "IAM & Identity",
			Description: "Unified Organization Policy supporting AWS Organizations SCPs, GCP Organization Policies, and Azure Policy Assignments.",
			AWS:         "aws_organizations_policy",
			GCP:         "google_org_policy_policy",
			Azure:       "azurerm_policy_assignment",
			HowItWorks:  "The `multicloud_org_policy` resource enforces organization-wide guardrails (region restrictions, encryption mandates, service allowlists) across AWS Organizations, GCP Org Policies, and Azure Policy.",
			Attributes:  []string{"`policy_name` (String, Required) Policy identifier.", "`target_scope` (String, Required) Target organization, OU, folder, project, or subscription.", "`policy_document` (String, Required) JSON/YAML policy rule document.", "`enforcement_mode` (String, Optional) 'ENFORCE' or 'DRY_RUN'."},
			BasicExample: `resource "multicloud_org_policy" "basic" {
  provider_type    = "aws"
  policy_name      = "restrict-regions-scp"
  target_scope     = "ou-abcd-12345678"
  policy_document  = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
  enforcement_mode = "ENFORCE"
}`,
			AdvancedExample: `resource "multicloud_org_policy" "gcp_advanced" {
  provider_type    = "gcp"
  policy_name      = "disable-serial-port"
  target_scope     = "folders/1234567890"
  policy_document  = "{\"constraint\":\"constraints/compute.disableSerialPortAccess\",\"enforce\":true}"
  enforcement_mode = "ENFORCE"
}`,
		},
		{
			Name:        "kubernetes_node_pool",
			Category:    "Container",
			Description: "Unified Kubernetes Node Pool supporting AWS EKS Node Groups, GCP GKE Node Pools, and Azure AKS Agent Pools.",
			AWS:         "aws_eks_node_group",
			GCP:         "google_container_node_pool",
			Azure:       "azurerm_kubernetes_cluster_node_pool",
			HowItWorks:  "The `multicloud_kubernetes_node_pool` resource provisions autoscaling CPU, Arm64, Spot, or GPU worker node pools attached to managed Kubernetes clusters across AWS EKS, GCP GKE, and Azure AKS.",
			Attributes:  []string{"`pool_name` (String, Required) Node pool identifier.", "`cluster_name` (String, Required) Parent Kubernetes cluster name.", "`instance_type` (String, Optional) Explicit node SKU.", "`architecture` (String, Optional) 'x86_64', 'arm64', or 'gpu'.", "`min_nodes` (Int64, Optional) Minimum node count.", "`max_nodes` (Int64, Optional) Maximum node count.", "`spot_enabled` (Bool, Optional) Use spot/preemptible capacity.", "`labels` (Map[String], Optional) Kubernetes node labels."},
			BasicExample: `resource "multicloud_kubernetes_node_pool" "basic" {
  provider_type = "aws"
  pool_name     = "graviton-workers"
  cluster_name  = "prod-eks-cluster"
  instance_type = "t4g.large"
  architecture  = "arm64"
  min_nodes     = 2
  max_nodes     = 10
}`,
			AdvancedExample: `resource "multicloud_kubernetes_node_pool" "gcp_advanced" {
  provider_type = "gcp"
  pool_name     = "spot-batch-pool"
  cluster_name  = "prod-gke-cluster"
  instance_type = "t2a-standard-4"
  architecture  = "arm64"
  spot_enabled  = true
  min_nodes     = 0
  max_nodes     = 20
  labels        = { "workload" = "batch" }
}`,
		},
		{
			Name:        "gpu_cluster",
			Category:    "Compute",
			Description: "Unified GPU Compute Cluster supporting AWS EC2 Capacity Blocks/Batch, GCP GKE/Vertex GPU Pools, and Azure ND-Series VMSS.",
			AWS:         "EC2 Capacity Block / AWS Batch",
			GCP:         "GKE / Vertex AI GPU Pool",
			Azure:       "Azure ND-Series VMSS",
			HowItWorks:  "The `multicloud_gpu_cluster` resource provisions high-throughput GPU compute clusters with EFA, GPUDirect, or InfiniBand networking for distributed AI training and inference.",
			Attributes:  []string{"`cluster_name` (String, Required) GPU cluster identifier.", "`gpu_type` (String, Required) GPU accelerator model (e.g., 'nvidia-h100', 'nvidia-a100', 'nvidia-l4').", "`gpu_count` (Int64, Optional) GPUs per node.", "`node_count` (Int64, Optional) Number of GPU nodes.", "`subnet_id` (String, Optional) Private VPC subnet ID.", "`interconnect_type` (String, Optional) 'EFA', 'GPUDirect', or 'InfiniBand'."},
			BasicExample: `resource "multicloud_gpu_cluster" "basic" {
  provider_type     = "gcp"
  cluster_name      = "llm-training-pool"
  gpu_type          = "nvidia-h100"
  gpu_count         = 8
  node_count        = 4
  interconnect_type = "GPUDirect"
}`,
			AdvancedExample: `resource "multicloud_gpu_cluster" "aws_advanced" {
  provider_type     = "aws"
  cluster_name      = "efa-training-cluster"
  gpu_type          = "nvidia-h100"
  gpu_count         = 8
  node_count        = 2
  interconnect_type = "EFA"
  extra_config      = { "aws_placement_group" = "cluster-pg-1" }
}`,
		},
		{
			Name:        "vm_image",
			Category:    "Compute",
			Description: "Unified Golden VM Image supporting AWS AMI, GCP Compute Engine Images, and Azure Compute Gallery Images.",
			AWS:         "aws_ami",
			GCP:         "google_compute_image",
			Azure:       "azurerm_shared_image",
			HowItWorks:  "The `multicloud_vm_image` resource registers hardened, encrypted golden operating system images across AWS AMIs, GCP Compute Images, and Azure Compute Galleries.",
			Attributes:  []string{"`image_name` (String, Required) Golden image identifier.", "`source_image_uri` (String, Required) Source snapshot, VHD, or storage URI.", "`os_type` (String, Optional) 'linux' or 'windows'.", "`architecture` (String, Optional) 'x86_64' or 'arm64'.", "`encryption_enabled` (Bool, Optional) Enable KMS encryption."},
			BasicExample: `resource "multicloud_vm_image" "basic" {
  provider_type      = "aws"
  image_name         = "hardened-ubuntu-2404-arm64"
  source_image_uri   = "s3://golden-images/ubuntu-2404.raw"
  os_type            = "linux"
  architecture       = "arm64"
  encryption_enabled = true
}`,
			AdvancedExample: `resource "multicloud_vm_image" "azure_advanced" {
  provider_type      = "azure"
  image_name         = "cis-rhel9-base"
  source_image_uri   = "https://images.blob.core.windows.net/vhds/rhel9.vhd"
  os_type            = "linux"
  architecture       = "x86_64"
  encryption_enabled = true
}`,
		},
		{
			Name:        "cron_job",
			Category:    "Compute",
			Description: "Unified Scheduled Cron Job supporting AWS EventBridge Scheduler, GCP Cloud Scheduler, and Azure Container Apps Jobs.",
			AWS:         "aws_scheduler_schedule",
			GCP:         "google_cloud_scheduler_job",
			Azure:       "azurerm_container_app_job",
			HowItWorks:  "The `multicloud_cron_job` resource configures managed serverless cron schedules that invoke HTTPS webhooks, queues, or functions across AWS, GCP, and Azure.",
			Attributes:  []string{"`job_name` (String, Required) Scheduled job identifier.", "`schedule_cron` (String, Required) Cron expression.", "`target_endpoint` (String, Required) Target HTTPS endpoint or queue URI.", "`http_method` (String, Optional) HTTP method ('POST', 'GET', 'PUT').", "`payload` (String, Optional) JSON request payload.", "`timezone` (String, Optional) IANA timezone."},
			BasicExample: `resource "multicloud_cron_job" "basic" {
  provider_type   = "gcp"
  job_name        = "nightly-report-trigger"
  schedule_cron   = "0 2 * * *"
  target_endpoint = "https://api.example.com/internal/reports/run"
  http_method     = "POST"
  timezone        = "UTC"
}`,
			AdvancedExample: `resource "multicloud_cron_job" "aws_advanced" {
  provider_type   = "aws"
  job_name        = "hourly-cache-warmup"
  schedule_cron   = "0 * * * *"
  target_endpoint = "https://api.example.com/internal/warmup"
  http_method     = "POST"
  payload         = "{\"scope\":\"global\"}"
  timezone        = "America/Chicago"
}`,
		},
		{
			Name:        "spot_pool",
			Category:    "Compute",
			Description: "Unified Spot Compute Pool supporting AWS EC2 Fleet Spot, GCP Spot MIGs, and Azure Spot VM Scale Sets.",
			AWS:         "aws_ec2_fleet",
			GCP:         "Spot Managed Instance Group",
			Azure:       "Spot VM Scale Set",
			HowItWorks:  "The `multicloud_spot_pool` resource provisions diversified preemptible/spot compute fleets with price caps and capacity-optimized placement across AWS, GCP, and Azure.",
			Attributes:  []string{"`pool_name` (String, Required) Spot pool identifier.", "`instance_types` (List[String], Required) Candidate SKUs.", "`target_capacity` (Int64, Optional) Desired capacity.", "`max_price_usd` (Float64, Optional) Max hourly bid in USD.", "`allocation_strategy` (String, Optional) Placement strategy."},
			BasicExample: `resource "multicloud_spot_pool" "basic" {
  provider_type       = "aws"
  pool_name           = "ci-runners-spot"
  instance_types      = ["t4g.large", "m7g.large", "c7g.large"]
  target_capacity     = 10
  max_price_usd       = 0.05
  allocation_strategy = "price-capacity-optimized"
}`,
			AdvancedExample: `resource "multicloud_spot_pool" "gcp_advanced" {
  provider_type   = "gcp"
  pool_name       = "render-farm-spot"
  instance_types  = ["n2-standard-4", "e2-standard-4"]
  target_capacity = 25
  max_price_usd   = 0.08
}`,
		},
		{
			Name:        "direct_connect",
			Category:    "Networking",
			Description: "Unified Dedicated Hybrid Interconnect supporting AWS Direct Connect, GCP Cloud Interconnect, and Azure ExpressRoute.",
			AWS:         "aws_dx_connection",
			GCP:         "google_compute_interconnect_attachment",
			Azure:       "azurerm_express_route_circuit",
			HowItWorks:  "The `multicloud_direct_connect` resource provisions dedicated private fiber interconnects with BGP routing between on-premises colocation facilities and cloud VPCs/VNets.",
			Attributes:  []string{"`connection_name` (String, Required) Interconnect identifier.", "`bandwidth_gbps` (Int64, Required) Circuit bandwidth in Gbps.", "`location` (String, Required) Peering colocation PoP.", "`vlan_id` (Int64, Optional) IEEE 802.1Q VLAN tag.", "`bgp_asn` (Int64, Optional) Customer BGP ASN."},
			BasicExample: `resource "multicloud_direct_connect" "basic" {
  provider_type   = "aws"
  connection_name = "dc-equinix-ch1"
  bandwidth_gbps  = 10
  location        = "EqCH1"
  vlan_id         = 100
  bgp_asn         = 65001
}`,
			AdvancedExample: `resource "multicloud_direct_connect" "azure_advanced" {
  provider_type   = "azure"
  connection_name = "er-chicago-primary"
  bandwidth_gbps  = 10
  location        = "Chicago"
  bgp_asn         = 65002
}`,
		},
		{
			Name:        "flow_log",
			Category:    "Networking",
			Description: "Unified VPC Flow Log supporting AWS VPC Flow Logs, GCP VPC Flow Logs, and Azure Network Watcher Flow Logs.",
			AWS:         "aws_flow_log",
			GCP:         "VPC Flow Logs",
			Azure:       "azurerm_network_watcher_flow_log",
			HowItWorks:  "The `multicloud_flow_log` resource captures IP traffic telemetry across virtual networks and subnets and streams records to object storage or log workspaces for security analytics.",
			Attributes:  []string{"`log_name` (String, Required) Flow log identifier.", "`network_id` (String, Required) Target VPC/VNet or subnet ID.", "`destination_uri` (String, Required) Destination bucket or log workspace URI.", "`traffic_type` (String, Optional) 'ALL', 'ACCEPT', or 'REJECT'.", "`aggregation_interval_sec` (Int64, Optional) Aggregation interval in seconds."},
			BasicExample: `resource "multicloud_flow_log" "basic" {
  provider_type   = "aws"
  log_name        = "prod-vpc-flow-logs"
  network_id      = "vpc-0123456789abcdef0"
  destination_uri = "s3://company-flow-logs"
  traffic_type    = "ALL"
}`,
			AdvancedExample: `resource "multicloud_flow_log" "gcp_advanced" {
  provider_type            = "gcp"
  log_name                 = "gke-subnet-flows"
  network_id               = "projects/my-proj/regions/us-central1/subnetworks/gke-subnet"
  destination_uri          = "gs://company-flow-logs-gcp"
  traffic_type             = "ALL"
  aggregation_interval_sec = 60
}`,
		},
		{
			Name:        "network_firewall",
			Category:    "Networking",
			Description: "Unified Stateful Network Firewall supporting AWS Network Firewall, GCP Cloud NGFW, and Azure Firewall.",
			AWS:         "aws_networkfirewall_firewall",
			GCP:         "google_network_security_firewall_endpoint",
			Azure:       "azurerm_firewall",
			HowItWorks:  "The `multicloud_network_firewall` resource deploys stateful L3-L7 deep packet inspection and threat-intelligence firewalls across AWS Network Firewall, GCP Cloud NGFW, and Azure Firewall.",
			Attributes:  []string{"`firewall_name` (String, Required) Firewall identifier.", "`network_id` (String, Required) Protected virtual network ID.", "`policy_json` (String, Optional) Firewall inspection rule policy JSON.", "`logging_enabled` (Bool, Optional) Enable alert/flow logs.", "`threat_intel_mode` (String, Optional) 'ALERT', 'DENY', or 'OFF'."},
			BasicExample: `resource "multicloud_network_firewall" "basic" {
  provider_type     = "aws"
  firewall_name     = "egress-inspection-fw"
  network_id        = "vpc-0123456789abcdef0"
  logging_enabled   = true
  threat_intel_mode = "DENY"
}`,
			AdvancedExample: `resource "multicloud_network_firewall" "azure_advanced" {
  provider_type     = "azure"
  firewall_name     = "hub-azfw-prod"
  network_id        = "/subscriptions/00000000/resourceGroups/hub-rg/providers/Microsoft.Network/virtualNetworks/hub-vnet"
  policy_json       = "{\"allow_egress_domains\":[\"*.googleapis.com\"]}"
  logging_enabled   = true
  threat_intel_mode = "DENY"
}`,
		},
		{
			Name:        "private_service",
			Category:    "Networking",
			Description: "Unified Private Service Publisher supporting AWS PrivateLink Endpoint Services, GCP Private Service Connect, and Azure Private Link Services.",
			AWS:         "aws_vpc_endpoint_service",
			GCP:         "google_compute_service_attachment",
			Azure:       "azurerm_private_link_service",
			HowItWorks:  "The `multicloud_private_service` resource publishes internal services privately across VPC/account boundaries without traversing the public internet.",
			Attributes:  []string{"`service_name` (String, Required) Published service identifier.", "`target_load_balancer_id` (String, Required) Backing internal load balancer ID.", "`acceptance_required` (Bool, Optional) Require explicit producer approval.", "`allowed_principals` (List[String], Optional) Permitted consumer account/project IDs."},
			BasicExample: `resource "multicloud_private_service" "basic" {
  provider_type           = "aws"
  service_name            = "payments-privatelink-svc"
  target_load_balancer_id = "arn:aws:elasticloadbalancing:us-west-2:123456789012:loadbalancer/net/payments-nlb/1234"
  acceptance_required     = true
}`,
			AdvancedExample: `resource "multicloud_private_service" "gcp_advanced" {
  provider_type           = "gcp"
  service_name            = "analytics-psc-attachment"
  target_load_balancer_id = "projects/my-proj/regions/us-central1/forwardingRules/internal-ilb"
  acceptance_required     = true
  allowed_principals      = ["consumer-project-a", "consumer-project-b"]
}`,
		},
		{
			Name:        "ingress_certificate_map",
			Category:    "Networking",
			Description: "Unified Ingress TLS Certificate Mapping supporting AWS ALB Listener Certificates, GCP Certificate Manager Maps, and Azure Front Door/App Gateway TLS Bindings.",
			AWS:         "ALB Listener Certificate",
			GCP:         "google_certificate_manager_certificate_map",
			Azure:       "App Gateway / Front Door TLS Binding",
			HowItWorks:  "The `multicloud_ingress_certificate_map` resource binds managed TLS certificates to SNI hostnames and enforces minimum TLS versions on edge load balancers.",
			Attributes:  []string{"`map_name` (String, Required) Certificate mapping identifier.", "`hostname` (String, Required) SNI FQDN hostname.", "`certificate_id` (String, Required) Managed TLS certificate ID.", "`load_balancer_id` (String, Required) Target load balancer or listener ID.", "`min_tls_version` (String, Optional) Minimum TLS version ('TLSv1.2' or 'TLSv1.3')."},
			BasicExample: `resource "multicloud_ingress_certificate_map" "basic" {
  provider_type    = "gcp"
  map_name         = "api-tls-map"
  hostname         = "api.example.com"
  certificate_id   = "projects/my-proj/locations/global/certificates/api-cert"
  load_balancer_id = "projects/my-proj/global/targetHttpsProxies/api-proxy"
  min_tls_version  = "TLSv1.3"
}`,
			AdvancedExample: `resource "multicloud_ingress_certificate_map" "aws_advanced" {
  provider_type    = "aws"
  map_name         = "checkout-alb-tls"
  hostname         = "checkout.example.com"
  certificate_id   = "arn:aws:acm:us-west-2:123456789012:certificate/abcd-1234"
  load_balancer_id = "arn:aws:elasticloadbalancing:us-west-2:123456789012:listener/app/web/1234/5678"
  min_tls_version  = "TLSv1.3"
}`,
		},
		{
			Name:        "db_read_replica",
			Category:    "Database",
			Description: "Unified Relational Database Read Replica supporting AWS RDS Read Replicas, GCP Cloud SQL Read Replicas, and Azure Flexible Server Replicas.",
			AWS:         "aws_db_instance (replicate_source_db)",
			GCP:         "google_sql_database_instance (READ_REPLICA)",
			Azure:       "PostgreSQL / MySQL Flexible Server Replica",
			HowItWorks:  "The `multicloud_db_read_replica` resource provisions asynchronous read replicas for horizontal read scaling and cross-region disaster recovery while enforcing non-public access policies.",
			Attributes:  []string{"`replica_name` (String, Required) Read replica identifier.", "`source_db_id` (String, Required) Primary database identifier.", "`size_tier` (String, Optional) Compute tier ('small', 'medium', 'large').", "`publicly_accessible` (Bool, Optional) Must remain false per security policy.", "`kms_key_id` (String, Optional) Customer-managed KMS key ID."},
			BasicExample: `resource "multicloud_db_read_replica" "basic" {
  provider_type       = "aws"
  replica_name        = "prod-orders-replica-east"
  source_db_id        = "prod-orders-db"
  size_tier           = "medium"
  publicly_accessible = false
}`,
			AdvancedExample: `resource "multicloud_db_read_replica" "gcp_advanced" {
  provider_type       = "gcp"
  replica_name        = "analytics-sql-replica"
  source_db_id        = "primary-postgres-sql"
  size_tier           = "large"
  publicly_accessible = false
  kms_key_id          = "projects/my-proj/locations/us-central1/keyRings/db/cryptoKeys/sql-key"
}`,
		},
		{
			Name:        "graph_database",
			Category:    "Database",
			Description: "Unified Managed Graph Database supporting AWS Neptune, GCP Spanner Graph, and Azure Cosmos DB for Gremlin.",
			AWS:         "aws_neptune_cluster",
			GCP:         "Spanner Graph",
			Azure:       "Cosmos DB Gremlin API",
			HowItWorks:  "The `multicloud_graph_database` resource provisions managed property-graph clusters supporting Gremlin, openCypher, and GQL with mandatory encryption at rest.",
			Attributes:  []string{"`database_name` (String, Required) Graph database identifier.", "`query_language` (String, Optional) 'gremlin', 'opencypher', or 'gql'.", "`size_tier` (String, Optional) Compute tier.", "`encryption_enabled` (Bool, Optional) Enable encryption at rest.", "`backup_retention_days` (Int64, Optional) Snapshot retention days."},
			BasicExample: `resource "multicloud_graph_database" "basic" {
  provider_type      = "aws"
  database_name      = "fraud-detection-graph"
  query_language     = "opencypher"
  size_tier          = "medium"
  encryption_enabled = true
}`,
			AdvancedExample: `resource "multicloud_graph_database" "azure_advanced" {
  provider_type         = "azure"
  database_name         = "knowledge-graph-cosmos"
  query_language        = "gremlin"
  size_tier             = "large"
  encryption_enabled    = true
  backup_retention_days = 14
}`,
		},
		{
			Name:        "timeseries_db",
			Category:    "Database",
			Description: "Unified Time-Series Database supporting AWS Timestream, GCP Bigtable Time-Series, and Azure Data Explorer (Kusto).",
			AWS:         "aws_timestreamwrite_database",
			GCP:         "Bigtable Time-Series",
			Azure:       "azurerm_kusto_cluster",
			HowItWorks:  "The `multicloud_timeseries_db` resource provisions high-ingest time-series databases with hot memory and cold storage retention tiers for IoT and observability telemetry.",
			Attributes:  []string{"`database_name` (String, Required) Time-series database identifier.", "`retention_days` (Int64, Optional) Cold storage retention days.", "`memory_retention_hours` (Int64, Optional) Hot in-memory retention hours.", "`encryption_enabled` (Bool, Optional) Enable encryption at rest."},
			BasicExample: `resource "multicloud_timeseries_db" "basic" {
  provider_type          = "aws"
  database_name          = "iot-sensor-metrics"
  memory_retention_hours = 24
  retention_days         = 365
  encryption_enabled     = true
}`,
			AdvancedExample: `resource "multicloud_timeseries_db" "azure_advanced" {
  provider_type      = "azure"
  database_name      = "telemetry-kusto-db"
  retention_days     = 180
  encryption_enabled = true
}`,
		},
		{
			Name:        "storage_lifecycle_policy",
			Category:    "Storage",
			Description: "Unified Object Storage Lifecycle Policy supporting AWS S3 Lifecycle Rules, GCP GCS Object Lifecycle, and Azure Blob Management Policies.",
			AWS:         "aws_s3_bucket_lifecycle_configuration",
			GCP:         "GCS lifecycle_rule",
			Azure:       "azurerm_storage_management_policy",
			HowItWorks:  "The `multicloud_storage_lifecycle_policy` resource automates archival storage tier transitions and object expiration for FinOps storage cost governance.",
			Attributes:  []string{"`policy_name` (String, Required) Lifecycle policy identifier.", "`bucket_name` (String, Required) Target storage bucket name.", "`transition_days` (Int64, Optional) Days before transitioning to archive tier.", "`target_storage_class` (String, Optional) 'GLACIER', 'ARCHIVE', or 'COLDLINE'.", "`expiration_days` (Int64, Optional) Days before object expiration."},
			BasicExample: `resource "multicloud_storage_lifecycle_policy" "basic" {
  provider_type        = "aws"
  policy_name          = "archive-logs-90d"
  bucket_name          = "prod-app-logs"
  transition_days      = 90
  target_storage_class = "GLACIER"
  expiration_days      = 365
}`,
			AdvancedExample: `resource "multicloud_storage_lifecycle_policy" "gcp_advanced" {
  provider_type        = "gcp"
  policy_name          = "coldline-backups"
  bucket_name          = "prod-gcs-backups"
  transition_days      = 30
  target_storage_class = "COLDLINE"
  expiration_days      = 730
}`,
		},
		{
			Name:        "backup_plan",
			Category:    "Disaster Recovery",
			Description: "Unified Automated Backup Plan supporting AWS Backup Plans, GCP Backup & DR Plans, and Azure Data Protection Backup Policies.",
			AWS:         "aws_backup_plan",
			GCP:         "google_backup_dr_backup_plan",
			Azure:       "azurerm_data_protection_backup_policy",
			HowItWorks:  "The `multicloud_backup_plan` resource defines scheduled snapshot policies, retention windows, and optional cross-region DR copies targeting a `multicloud_backup_vault`.",
			Attributes:  []string{"`plan_name` (String, Required) Backup plan identifier.", "`vault_name` (String, Required) Target backup vault name.", "`schedule_cron` (String, Required) Cron schedule expression.", "`retention_days` (Int64, Optional) Recovery point retention days.", "`cross_region_copy` (Bool, Optional) Replicate snapshots across regions."},
			BasicExample: `resource "multicloud_backup_plan" "basic" {
  provider_type     = "aws"
  plan_name         = "daily-prod-backup"
  vault_name        = "prod-dr-vault"
  schedule_cron     = "0 3 * * *"
  retention_days    = 35
  cross_region_copy = true
}`,
			AdvancedExample: `resource "multicloud_backup_plan" "gcp_advanced" {
  provider_type     = "gcp"
  plan_name         = "weekly-compliance-backup"
  vault_name        = "compliance-vault-gcp"
  schedule_cron     = "0 4 * * 0"
  retention_days    = 365
  cross_region_copy = true
}`,
		},
		{
			Name:        "data_catalog",
			Category:    "Analytics",
			Description: "Unified Enterprise Data Catalog supporting AWS Glue Data Catalog, GCP Dataplex, and Azure Microsoft Purview.",
			AWS:         "aws_glue_catalog_database",
			GCP:         "google_dataplex_lake",
			Azure:       "azurerm_purview_account",
			HowItWorks:  "The `multicloud_data_catalog` resource provisions unified schema registries and data lake governance catalogs with encryption at rest across AWS Glue, GCP Dataplex, and Azure Purview.",
			Attributes:  []string{"`catalog_name` (String, Required) Data catalog identifier.", "`description` (String, Optional) Catalog description.", "`location_uri` (String, Optional) Root data lake URI.", "`encryption_enabled` (Bool, Optional) Enable KMS encryption."},
			BasicExample: `resource "multicloud_data_catalog" "basic" {
  provider_type      = "aws"
  catalog_name       = "enterprise_lake_catalog"
  location_uri       = "s3://company-data-lake/curated/"
  encryption_enabled = true
}`,
			AdvancedExample: `resource "multicloud_data_catalog" "gcp_advanced" {
  provider_type      = "gcp"
  catalog_name       = "analytics-dataplex-lake"
  description        = "Unified governed data mesh"
  location_uri       = "gs://company-data-lake-gcp/"
  encryption_enabled = true
}`,
		},
		{
			Name:        "email_service",
			Category:    "Messaging",
			Description: "Unified Transactional Email Service supporting AWS SES v2, GCP Email Relay, and Azure Communication Services Email.",
			AWS:         "aws_sesv2_email_identity",
			GCP:         "Email Relay / PubSub Bridge",
			Azure:       "azurerm_email_communication_service",
			HowItWorks:  "The `multicloud_email_service` resource configures verified sending domains, DKIM signing, and SPF-aligned MAIL FROM subdomains for transactional email delivery.",
			Attributes:  []string{"`identity_name` (String, Required) Email identity identifier.", "`domain_name` (String, Required) Verified sending domain.", "`dkim_enabled` (Bool, Optional) Enable DKIM signing.", "`mail_from_domain` (String, Optional) Custom MAIL FROM subdomain."},
			BasicExample: `resource "multicloud_email_service" "basic" {
  provider_type    = "aws"
  identity_name    = "transactional-mailer"
  domain_name      = "mail.example.com"
  dkim_enabled     = true
  mail_from_domain = "bounce.mail.example.com"
}`,
			AdvancedExample: `resource "multicloud_email_service" "azure_advanced" {
  provider_type = "azure"
  identity_name = "notifications-acs-email"
  domain_name   = "notify.example.com"
  dkim_enabled  = true
}`,
		},
		{
			Name:        "notification_channel",
			Category:    "Observability",
			Description: "Unified Alert Notification Channel supporting AWS SNS Subscriptions/Chatbot, GCP Cloud Monitoring Notification Channels, and Azure Monitor Action Groups.",
			AWS:         "aws_sns_topic_subscription",
			GCP:         "google_monitoring_notification_channel",
			Azure:       "azurerm_monitor_action_group",
			HowItWorks:  "The `multicloud_notification_channel` resource routes metric, budget, and security alerts to email, Slack, PagerDuty, or HTTPS webhooks across AWS, GCP, and Azure.",
			Attributes:  []string{"`channel_name` (String, Required) Notification channel identifier.", "`channel_type` (String, Required) 'email', 'slack', 'pagerduty', or 'webhook'.", "`endpoint` (String, Required) Destination address or HTTPS webhook URL.", "`enabled` (Bool, Optional) Enable delivery."},
			BasicExample: `resource "multicloud_notification_channel" "basic" {
  provider_type = "gcp"
  channel_name  = "sre-oncall-email"
  channel_type  = "email"
  endpoint      = "sre-alerts@example.com"
  enabled       = true
}`,
			AdvancedExample: `resource "multicloud_notification_channel" "azure_advanced" {
  provider_type = "azure"
  channel_name  = "ops-webhook-action-group"
  channel_type  = "webhook"
  endpoint      = "https://alerts.example.com/hooks/multicloud"
  enabled       = true
}`,
		},
		{
			Name:        "synthetic_canary",
			Category:    "Observability",
			Description: "Unified Synthetic Monitoring Canary supporting AWS CloudWatch Synthetics, GCP Cloud Monitoring Uptime Checks, and Azure Application Insights Standard Tests.",
			AWS:         "aws_synthetics_canary",
			GCP:         "google_monitoring_uptime_check_config",
			Azure:       "azurerm_application_insights_standard_web_test",
			HowItWorks:  "The `multicloud_synthetic_canary` resource executes scheduled synthetic availability and multi-step HTTP probes against critical endpoints with pre-apply secret scanning on probe scripts.",
			Attributes:  []string{"`canary_name` (String, Required) Canary identifier.", "`target_url` (String, Required) Probed HTTPS URL.", "`schedule_minutes` (Int64, Optional) Interval in minutes.", "`script_content` (String, Optional) Custom synthetic probe script.", "`timeout_seconds` (Int64, Optional) Timeout in seconds."},
			BasicExample: `resource "multicloud_synthetic_canary" "basic" {
  provider_type    = "aws"
  canary_name      = "checkout-health-canary"
  target_url       = "https://api.example.com/healthz"
  schedule_minutes = 5
  timeout_seconds  = 15
}`,
			AdvancedExample: `resource "multicloud_synthetic_canary" "gcp_advanced" {
  provider_type    = "gcp"
  canary_name      = "global-login-uptime"
  target_url       = "https://auth.example.com/ready"
  schedule_minutes = 1
  timeout_seconds  = 10
}`,
		},
		{
			Name:        "ai_guardrail",
			Category:    "Analytics",
			Description: "Unified AI Safety Guardrail supporting AWS Bedrock Guardrails, GCP Model Armor Templates, and Azure AI Content Safety Policies.",
			AWS:         "aws_bedrock_guardrail",
			GCP:         "Model Armor Template",
			Azure:       "Azure AI Content Safety Policy",
			HowItWorks:  "The `multicloud_ai_guardrail` resource enforces PII redaction, prompt-injection shields, and blocked-topic content filters for generative AI endpoints across AWS Bedrock, GCP Model Armor, and Azure AI.",
			Attributes:  []string{"`guardrail_name` (String, Required) Guardrail identifier.", "`blocked_topics` (List[String], Optional) Denied topic categories.", "`pii_redaction_enabled` (Bool, Optional) Mask PII in prompts and outputs.", "`prompt_injection_shield` (Bool, Optional) Block prompt injection/jailbreak attempts.", "`policy_json` (String, Optional) Custom content filter threshold policy JSON."},
			BasicExample: `resource "multicloud_ai_guardrail" "basic" {
  provider_type           = "aws"
  guardrail_name          = "enterprise-llm-safety"
  blocked_topics          = ["financial_advice", "medical_diagnosis"]
  pii_redaction_enabled   = true
  prompt_injection_shield = true
}`,
			AdvancedExample: `resource "multicloud_ai_guardrail" "gcp_advanced" {
  provider_type           = "gcp"
  guardrail_name          = "vertex-model-armor-prod"
  pii_redaction_enabled   = true
  prompt_injection_shield = true
  policy_json             = "{\"severity_threshold\":\"MEDIUM\"}"
}`,
		},
		{
			Name:        "model_registry",
			Category:    "Analytics",
			Description: "Unified ML Model Registry supporting AWS SageMaker Model Registry, GCP Vertex AI Model Registry, and Azure ML Registries.",
			AWS:         "aws_sagemaker_model_package_group",
			GCP:         "Vertex AI Model Registry",
			Azure:       "Azure ML Registry",
			HowItWorks:  "The `multicloud_model_registry` resource manages versioned, KMS-encrypted machine learning model artifacts and promotion lifecycles across AWS SageMaker, GCP Vertex AI, and Azure ML.",
			Attributes:  []string{"`registry_name` (String, Required) Model registry identifier.", "`framework` (String, Optional) ML framework ('pytorch', 'tensorflow', 'onnx', 'xgboost').", "`description` (String, Optional) Registry description.", "`encryption_enabled` (Bool, Optional) Enable KMS encryption for model weights."},
			BasicExample: `resource "multicloud_model_registry" "basic" {
  provider_type      = "aws"
  registry_name      = "fraud-classifier-models"
  framework          = "pytorch"
  description        = "Production fraud scoring model lineage"
  encryption_enabled = true
}`,
			AdvancedExample: `resource "multicloud_model_registry" "gcp_advanced" {
  provider_type      = "gcp"
  registry_name      = "recommender-vertex-registry"
  framework          = "onnx"
  encryption_enabled = true
}`,
		},
	}

	for _, r := range resources {
		attrDocs := ""
		for _, attr := range r.Attributes {
			attrDocs += fmt.Sprintf("- %s\n", attr)
		}
		attrDocs += "- `region` (String, Optional) Target placement region.\n"
		attrDocs += "- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.\n"

		resourceDoc := fmt.Sprintf(`---
# subcategory: "%s"
page_title: "multicloud_%s Resource - terraform-provider-multicloud"
description: |-
  %s
---

# multicloud_%s (Resource)

%s

## Cloud Targets
- **AWS Target:** %s
- **GCP Target:** %s
- **Azure Target:** %s

## How It Works

%s

## Example Usage

### Basic Usage
`+"```hcl"+`
%s
`+"```"+`

### Advanced Usage with Cloud Escape Hatches (`+"`extra_config`"+`)
`+"```hcl"+`
%s
`+"```"+`

## Schema Attributes

### Required
- `+"`provider_type`"+` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
%s
### Read-Only
- `+"`id`"+` (String) State resource identifier (<cloud>/<region>/<name>).
`, r.Category, r.Name, r.Description, r.Name, r.Description, r.AWS, r.GCP, r.Azure, r.HowItWorks, r.BasicExample, r.AdvancedExample, attrDocs)

		filename := fmt.Sprintf("%s.md", r.Name)
		docPath := filepath.Join(docsDir, filename)
		/* #nosec G306 G703 */
		if err := os.WriteFile(docPath, []byte(resourceDoc), 0600); err != nil {
			fmt.Printf("Error writing %s: %v\n", filename, err)
			os.Exit(1)
		}
	}

	fmt.Printf("[Doc Generator] Successfully generated multi-example registry documentation with 'How It Works' sections for all %d unified resources in %s/\n", len(resources), docsDir)
}
