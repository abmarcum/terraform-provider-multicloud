package resources

import (
	"context"
	"strings"

	"github.com/abmarcum/multi-cloud-provider/internal/cloud/adapters"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &KubernetesNodePoolResource{}
var _ resource.ResourceWithImportState = &KubernetesNodePoolResource{}

type KubernetesNodePoolResource struct {
	clientManager interface{}
}

type KubernetesNodePoolModel struct {
	ID           types.String `tfsdk:"id"`
	PoolName     types.String `tfsdk:"pool_name"`
	ProviderType types.String `tfsdk:"provider_type"`
	Region       types.String `tfsdk:"region"`
	ClusterName  types.String `tfsdk:"cluster_name"`
	InstanceType types.String `tfsdk:"instance_type"`
	Architecture types.String `tfsdk:"architecture"`
	MinNodes     types.Int64  `tfsdk:"min_nodes"`
	MaxNodes     types.Int64  `tfsdk:"max_nodes"`
	SpotEnabled  types.Bool   `tfsdk:"spot_enabled"`
	Labels       types.Map    `tfsdk:"labels"`
	ExtraConfig  types.Map    `tfsdk:"extra_config"`
}

func NewKubernetesNodePoolResource() resource.Resource {
	return &KubernetesNodePoolResource{}
}

func (r *KubernetesNodePoolResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kubernetes_node_pool"
}

func (r *KubernetesNodePoolResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Multi-Cloud Kubernetes Node Pool resource supporting AWS EKS Node Groups, GCP GKE Node Pools, and Azure AKS Agent Pools.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"pool_name": schema.StringAttribute{
				Required:    true,
				Description: "Unique identifier name for the kubernetes_node_pool resource.",
			},
			"provider_type": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Target cloud provider ('aws', 'gcp', or 'azure').",
			},
			"region": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Target cloud placement region.",
			},
			"cluster_name": schema.StringAttribute{
				Required:    true,
				Description: "Parent managed Kubernetes cluster name.",
			},
			"instance_type": schema.StringAttribute{
				Optional:    true,
				Description: "Explicit worker node instance SKU (e.g., 'm6i.large', 't4g.large', 'n2-standard-2').",
			},
			"architecture": schema.StringAttribute{
				Optional:    true,
				Description: "CPU/accelerator architecture ('x86_64', 'arm64', or 'gpu').",
			},
			"min_nodes": schema.Int64Attribute{
				Optional:    true,
				Description: "Minimum autoscaling node count.",
			},
			"max_nodes": schema.Int64Attribute{
				Optional:    true,
				Description: "Maximum autoscaling node count.",
			},
			"spot_enabled": schema.BoolAttribute{
				Optional:    true,
				Description: "Provision preemptible/spot worker nodes for cost savings.",
			},
			"labels": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Kubernetes node labels applied to scheduled workers.",
			},
			"extra_config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Cloud-specific escape hatch key-value parameters passed to upstream cloud SDKs.",
			},
		},
	}
}

func (r *KubernetesNodePoolResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clientManager = req.ProviderData
}

func (r *KubernetesNodePoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan KubernetesNodePoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	providerType := strings.ToLower(plan.ProviderType.ValueString())
	reg := ""
	if !plan.Region.IsNull() && !plan.Region.IsUnknown() {
		reg = plan.Region.ValueString()
	} else {
		plan.Region = types.StringNull()
	}
	extraAttrs := make(map[string]interface{}, 2)
	if !plan.InstanceType.IsNull() && !plan.InstanceType.IsUnknown() && plan.InstanceType.ValueString() != "" {
		extraAttrs["instance_type"] = plan.InstanceType.ValueString()
	}
	if m := extractStringMap(plan.Labels); len(m) > 0 {
		extraAttrs["labels"] = m
	}
	res, err := adapters.CreateCloudResource(ctx, providerType, "kubernetes_node_pool", plan.PoolName.ValueString(), reg, buildResourceExtraAttrs(r.clientManager, providerType, plan.ExtraConfig, extraAttrs))
	if err != nil {
		resp.Diagnostics.AddError("Cloud Provision Error", err.Error())
		return
	}
	plan.ID = types.StringValue(res.ID)
	if plan.Region.IsUnknown() {
		if val, ok := res.Attributes["region"].(string); ok && val != "" {
			plan.Region = types.StringValue(val)
		} else {
			plan.Region = types.StringValue("us-central1")
		}
	}
	if plan.Labels.IsUnknown() {
		plan.Labels = types.MapNull(types.StringType)
	}
	if plan.ExtraConfig.IsUnknown() {
		plan.ExtraConfig = types.MapNull(types.StringType)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *KubernetesNodePoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state KubernetesNodePoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !readResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "kubernetes_node_pool", state.PoolName.ValueString(), state.ExtraConfig, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *KubernetesNodePoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan KubernetesNodePoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	extraAttrs := make(map[string]interface{}, 2)
	if !plan.InstanceType.IsNull() && !plan.InstanceType.IsUnknown() && plan.InstanceType.ValueString() != "" {
		extraAttrs["instance_type"] = plan.InstanceType.ValueString()
	}
	if m := extractStringMap(plan.Labels); len(m) > 0 {
		extraAttrs["labels"] = m
	}
	if !updateResourceLifecycle(ctx, r.clientManager, plan.ProviderType, plan.Region, "kubernetes_node_pool", plan.PoolName.ValueString(), plan.ExtraConfig, extraAttrs, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *KubernetesNodePoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state KubernetesNodePoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "kubernetes_node_pool", state.PoolName.ValueString(), state.ExtraConfig, resp)
}

func (r *KubernetesNodePoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
