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

var _ resource.Resource = &OrgPolicyResource{}
var _ resource.ResourceWithImportState = &OrgPolicyResource{}

type OrgPolicyResource struct {
	clientManager interface{}
}

type OrgPolicyModel struct {
	ID              types.String `tfsdk:"id"`
	PolicyName      types.String `tfsdk:"policy_name"`
	ProviderType    types.String `tfsdk:"provider_type"`
	Region          types.String `tfsdk:"region"`
	TargetScope     types.String `tfsdk:"target_scope"`
	PolicyDocument  types.String `tfsdk:"policy_document"`
	EnforcementMode types.String `tfsdk:"enforcement_mode"`
	ExtraConfig     types.Map    `tfsdk:"extra_config"`
}

func NewOrgPolicyResource() resource.Resource {
	return &OrgPolicyResource{}
}

func (r *OrgPolicyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_org_policy"
}

func (r *OrgPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Multi-Cloud Organization Policy resource supporting AWS Organizations SCPs, GCP Organization Policies, and Azure Policy Assignments.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"policy_name": schema.StringAttribute{
				Required:    true,
				Description: "Unique identifier name for the org_policy resource.",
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
			"target_scope": schema.StringAttribute{
				Required:    true,
				Description: "Target organization, OU, folder, project, or subscription identifier.",
			},
			"policy_document": schema.StringAttribute{
				Required:    true,
				Description: "JSON/YAML policy document or constraint rule definition.",
			},
			"enforcement_mode": schema.StringAttribute{
				Optional:    true,
				Description: "Enforcement mode ('ENFORCE' or 'DRY_RUN').",
			},
			"extra_config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Cloud-specific escape hatch key-value parameters passed to upstream cloud SDKs.",
			},
		},
	}
}

func (r *OrgPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clientManager = req.ProviderData
}

func (r *OrgPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan OrgPolicyModel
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
	if !plan.PolicyDocument.IsNull() && !plan.PolicyDocument.IsUnknown() && plan.PolicyDocument.ValueString() != "" {
		extraAttrs["policy_document"] = plan.PolicyDocument.ValueString()
	}
	res, err := adapters.CreateCloudResource(ctx, providerType, "org_policy", plan.PolicyName.ValueString(), reg, buildResourceExtraAttrs(r.clientManager, providerType, plan.ExtraConfig, extraAttrs))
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

func (r *OrgPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state OrgPolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !readResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "org_policy", state.PolicyName.ValueString(), state.ExtraConfig, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *OrgPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan OrgPolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	extraAttrs := make(map[string]interface{}, 1)
	if !plan.PolicyDocument.IsNull() && !plan.PolicyDocument.IsUnknown() && plan.PolicyDocument.ValueString() != "" {
		extraAttrs["policy_document"] = plan.PolicyDocument.ValueString()
	}
	if !updateResourceLifecycle(ctx, r.clientManager, plan.ProviderType, plan.Region, "org_policy", plan.PolicyName.ValueString(), plan.ExtraConfig, extraAttrs, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *OrgPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state OrgPolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "org_policy", state.PolicyName.ValueString(), state.ExtraConfig, resp)
}

func (r *OrgPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
