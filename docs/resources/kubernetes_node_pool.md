---
# subcategory: "Container"
page_title: "multicloud_kubernetes_node_pool Resource - terraform-provider-multicloud"
description: |-
  Unified Kubernetes Node Pool supporting AWS EKS Node Groups, GCP GKE Node Pools, and Azure AKS Agent Pools.
---

# multicloud_kubernetes_node_pool (Resource)

Unified Kubernetes Node Pool supporting AWS EKS Node Groups, GCP GKE Node Pools, and Azure AKS Agent Pools.

## Cloud Targets
- **AWS Target:** aws_eks_node_group
- **GCP Target:** google_container_node_pool
- **Azure Target:** azurerm_kubernetes_cluster_node_pool

## How It Works

The `multicloud_kubernetes_node_pool` resource provisions autoscaling CPU, Arm64, Spot, or GPU worker node pools attached to managed Kubernetes clusters across AWS EKS, GCP GKE, and Azure AKS.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_kubernetes_node_pool" "basic" {
  provider_type = "aws"
  pool_name     = "graviton-workers"
  cluster_name  = "prod-eks-cluster"
  instance_type = "t4g.large"
  architecture  = "arm64"
  min_nodes     = 2
  max_nodes     = 10
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_kubernetes_node_pool" "gcp_advanced" {
  provider_type = "gcp"
  pool_name     = "spot-batch-pool"
  cluster_name  = "prod-gke-cluster"
  instance_type = "t2a-standard-4"
  architecture  = "arm64"
  spot_enabled  = true
  min_nodes     = 0
  max_nodes     = 20
  labels        = { "workload" = "batch" }
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `pool_name` (String, Required) Node pool identifier.
- `cluster_name` (String, Required) Parent Kubernetes cluster name.
- `instance_type` (String, Optional) Explicit node SKU.
- `architecture` (String, Optional) 'x86_64', 'arm64', or 'gpu'.
- `min_nodes` (Int64, Optional) Minimum node count.
- `max_nodes` (Int64, Optional) Maximum node count.
- `spot_enabled` (Bool, Optional) Use spot/preemptible capacity.
- `labels` (Map[String], Optional) Kubernetes node labels.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
