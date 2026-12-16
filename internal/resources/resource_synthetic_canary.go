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

var _ resource.Resource = &SyntheticCanaryResource{}
var _ resource.ResourceWithImportState = &SyntheticCanaryResource{}

type SyntheticCanaryResource struct {
	clientManager interface{}
}

type SyntheticCanaryModel struct {
	ID              types.String `tfsdk:"id"`
	CanaryName      types.String `tfsdk:"canary_name"`
	ProviderType    types.String `tfsdk:"provider_type"`
	Region          types.String `tfsdk:"region"`
	TargetURL       types.String `tfsdk:"target_url"`
	ScheduleMinutes types.Int64  `tfsdk:"schedule_minutes"`
	ScriptContent   types.String `tfsdk:"script_content"`
	TimeoutSeconds  types.Int64  `tfsdk:"timeout_seconds"`
	ExtraConfig     types.Map    `tfsdk:"extra_config"`
}

func NewSyntheticCanaryResource() resource.Resource {
	return &SyntheticCanaryResource{}
}

func (r *SyntheticCanaryResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_synthetic_canary"
}

func (r *SyntheticCanaryResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Multi-Cloud Synthetic Monitoring Canary resource supporting AWS CloudWatch Synthetics, GCP Cloud Monitoring Uptime Checks, and Azure Application Insights Standard Tests.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"canary_name": schema.StringAttribute{
				Required:    true,
				Description: "Unique identifier name for the synthetic_canary resource.",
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
			"target_url": schema.StringAttribute{
				Required:    true,
				Description: "HTTPS endpoint URL probed by the synthetic canary.",
			},
			"schedule_minutes": schema.Int64Attribute{
				Optional:    true,
				Description: "Probe execution interval in minutes.",
			},
			"script_content": schema.StringAttribute{
				Optional:    true,
				Description: "Optional multi-step synthetic probe script.",
			},
			"timeout_seconds": schema.Int64Attribute{
				Optional:    true,
				Description: "Maximum probe execution timeout in seconds.",
			},
			"extra_config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Cloud-specific escape hatch key-value parameters passed to upstream cloud SDKs.",
			},
		},
	}
}

func (r *SyntheticCanaryResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clientManager = req.ProviderData
}

func (r *SyntheticCanaryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SyntheticCanaryModel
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
	if !plan.ScriptContent.IsNull() && !plan.ScriptContent.IsUnknown() && plan.ScriptContent.ValueString() != "" {
		extraAttrs["script_content"] = plan.ScriptContent.ValueString()
	}
	res, err := adapters.CreateCloudResource(ctx, providerType, "synthetic_canary", plan.CanaryName.ValueString(), reg, buildResourceExtraAttrs(r.clientManager, providerType, plan.ExtraConfig, extraAttrs))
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

func (r *SyntheticCanaryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SyntheticCanaryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !readResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "synthetic_canary", state.CanaryName.ValueString(), state.ExtraConfig, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *SyntheticCanaryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan SyntheticCanaryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	extraAttrs := make(map[string]interface{}, 1)
	if !plan.ScriptContent.IsNull() && !plan.ScriptContent.IsUnknown() && plan.ScriptContent.ValueString() != "" {
		extraAttrs["script_content"] = plan.ScriptContent.ValueString()
	}
	if !updateResourceLifecycle(ctx, r.clientManager, plan.ProviderType, plan.Region, "synthetic_canary", plan.CanaryName.ValueString(), plan.ExtraConfig, extraAttrs, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *SyntheticCanaryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SyntheticCanaryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "synthetic_canary", state.CanaryName.ValueString(), state.ExtraConfig, resp)
}

func (r *SyntheticCanaryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
