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

var _ resource.Resource = &NetworkFirewallResource{}
var _ resource.ResourceWithImportState = &NetworkFirewallResource{}

type NetworkFirewallResource struct {
	clientManager interface{}
}

type NetworkFirewallModel struct {
	ID              types.String `tfsdk:"id"`
	FirewallName    types.String `tfsdk:"firewall_name"`
	ProviderType    types.String `tfsdk:"provider_type"`
	Region          types.String `tfsdk:"region"`
	NetworkID       types.String `tfsdk:"network_id"`
	PolicyJSON      types.String `tfsdk:"policy_json"`
	LoggingEnabled  types.Bool   `tfsdk:"logging_enabled"`
	ThreatIntelMode types.String `tfsdk:"threat_intel_mode"`
	ExtraConfig     types.Map    `tfsdk:"extra_config"`
}

func NewNetworkFirewallResource() resource.Resource {
	return &NetworkFirewallResource{}
}

func (r *NetworkFirewallResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network_firewall"
}

func (r *NetworkFirewallResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Multi-Cloud Stateful Network Firewall resource supporting AWS Network Firewall, GCP Cloud NGFW, and Azure Firewall.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"firewall_name": schema.StringAttribute{
				Required:    true,
				Description: "Unique identifier name for the network_firewall resource.",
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
			"network_id": schema.StringAttribute{
				Required:    true,
				Description: "Parent virtual network ID protected by the firewall.",
			},
			"policy_json": schema.StringAttribute{
				Optional:    true,
				Description: "Stateful/stateless L3-L7 firewall inspection rule policy JSON.",
			},
			"logging_enabled": schema.BoolAttribute{
				Optional:    true,
				Description: "Enable alert and flow telemetry logging.",
			},
			"threat_intel_mode": schema.StringAttribute{
				Optional:    true,
				Description: "Threat intelligence action ('ALERT', 'DENY', or 'OFF').",
			},
			"extra_config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Cloud-specific escape hatch key-value parameters passed to upstream cloud SDKs.",
			},
		},
	}
}

func (r *NetworkFirewallResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clientManager = req.ProviderData
}

func (r *NetworkFirewallResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan NetworkFirewallModel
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
	extraAttrs := make(map[string]interface{}, 1)
	if !plan.PolicyJSON.IsNull() && !plan.PolicyJSON.IsUnknown() && plan.PolicyJSON.ValueString() != "" {
		extraAttrs["policy_json"] = plan.PolicyJSON.ValueString()
	}
	res, err := adapters.CreateCloudResource(ctx, providerType, "network_firewall", plan.FirewallName.ValueString(), reg, buildResourceExtraAttrs(r.clientManager, providerType, plan.ExtraConfig, extraAttrs))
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
	if plan.ExtraConfig.IsUnknown() {
		plan.ExtraConfig = types.MapNull(types.StringType)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *NetworkFirewallResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state NetworkFirewallModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !readResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "network_firewall", state.FirewallName.ValueString(), state.ExtraConfig, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *NetworkFirewallResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan NetworkFirewallModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	extraAttrs := make(map[string]interface{}, 1)
	if !plan.PolicyJSON.IsNull() && !plan.PolicyJSON.IsUnknown() && plan.PolicyJSON.ValueString() != "" {
		extraAttrs["policy_json"] = plan.PolicyJSON.ValueString()
	}
	if !updateResourceLifecycle(ctx, r.clientManager, plan.ProviderType, plan.Region, "network_firewall", plan.FirewallName.ValueString(), plan.ExtraConfig, extraAttrs, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *NetworkFirewallResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state NetworkFirewallModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "network_firewall", state.FirewallName.ValueString(), state.ExtraConfig, resp)
}

func (r *NetworkFirewallResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
