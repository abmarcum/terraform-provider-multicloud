---
# subcategory: "Compute"
page_title: "multicloud_gpu_cluster Resource - terraform-provider-multicloud"
description: |-
  Unified GPU Compute Cluster supporting AWS EC2 Capacity Blocks/Batch, GCP GKE/Vertex GPU Pools, and Azure ND-Series VMSS.
---

# multicloud_gpu_cluster (Resource)

Unified GPU Compute Cluster supporting AWS EC2 Capacity Blocks/Batch, GCP GKE/Vertex GPU Pools, and Azure ND-Series VMSS.

## Cloud Targets
- **AWS Target:** EC2 Capacity Block / AWS Batch
- **GCP Target:** GKE / Vertex AI GPU Pool
- **Azure Target:** Azure ND-Series VMSS

## How It Works

The `multicloud_gpu_cluster` resource provisions high-throughput GPU compute clusters with EFA, GPUDirect, or InfiniBand networking for distributed AI training and inference.

## Example Usage

### Basic Usage
```hcl
resource "multicloud_gpu_cluster" "basic" {
  provider_type     = "gcp"
  cluster_name      = "llm-training-pool"
  gpu_type          = "nvidia-h100"
  gpu_count         = 8
  node_count        = 4
  interconnect_type = "GPUDirect"
}
```

### Advanced Usage with Cloud Escape Hatches (`extra_config`)
```hcl
resource "multicloud_gpu_cluster" "aws_advanced" {
  provider_type     = "aws"
  cluster_name      = "efa-training-cluster"
  gpu_type          = "nvidia-h100"
  gpu_count         = 8
  node_count        = 2
  interconnect_type = "EFA"
  extra_config      = { "aws_placement_group" = "cluster-pg-1" }
}
```

## Schema Attributes

### Required
- `provider_type` (String) Target cloud provider ('aws', 'gcp', or 'azure').

### Resource-Specific & Optional Attributes
- `cluster_name` (String, Required) GPU cluster identifier.
- `gpu_type` (String, Required) GPU accelerator model (e.g., 'nvidia-h100', 'nvidia-a100', 'nvidia-l4').
- `gpu_count` (Int64, Optional) GPUs per node.
- `node_count` (Int64, Optional) Number of GPU nodes.
- `subnet_id` (String, Optional) Private VPC subnet ID.
- `interconnect_type` (String, Optional) 'EFA', 'GPUDirect', or 'InfiniBand'.
- `region` (String, Optional) Target placement region.
- `extra_config` (Map[String], Optional) Cloud-specific escape hatch key-value parameters passed through to upstream cloud SDKs.

### Read-Only
- `id` (String) State resource identifier (<cloud>/<region>/<name>).
