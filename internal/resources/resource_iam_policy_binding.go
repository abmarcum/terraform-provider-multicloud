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

var _ resource.Resource = &IAMPolicyBindingResource{}
var _ resource.ResourceWithImportState = &IAMPolicyBindingResource{}

type IAMPolicyBindingResource struct {
	clientManager interface{}
}

type IAMPolicyBindingModel struct {
	ID                  types.String `tfsdk:"id"`
	BindingName         types.String `tfsdk:"binding_name"`
	ProviderType        types.String `tfsdk:"provider_type"`
	Region              types.String `tfsdk:"region"`
	Principal           types.String `tfsdk:"principal"`
	RoleID              types.String `tfsdk:"role_id"`
	Scope               types.String `tfsdk:"scope"`
	ConditionExpression types.String `tfsdk:"condition_expression"`
	ExtraConfig         types.Map    `tfsdk:"extra_config"`
}

func NewIAMPolicyBindingResource() resource.Resource {
	return &IAMPolicyBindingResource{}
}

func (r *IAMPolicyBindingResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_iam_policy_binding"
}

func (r *IAMPolicyBindingResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Multi-Cloud IAM Policy Binding resource supporting AWS IAM Role Policy Attachments, GCP IAM Bindings, and Azure Role Assignments.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"binding_name": schema.StringAttribute{
				Required:    true,
				Description: "Unique identifier name for the iam_policy_binding resource.",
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
			"principal": schema.StringAttribute{
				Required:    true,
				Description: "Identity principal (role ARN, service account email, or managed identity object ID).",
			},
			"role_id": schema.StringAttribute{
				Required:    true,
				Description: "Policy ARN, IAM role name, or Azure built-in/custom role definition ID.",
			},
			"scope": schema.StringAttribute{
				Optional:    true,
				Description: "Target resource, project, or subscription scope for the IAM binding.",
			},
			"condition_expression": schema.StringAttribute{
				Optional:    true,
				Description: "Optional CEL/IAM condition expression restricting when the binding applies.",
			},
			"extra_config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Cloud-specific escape hatch key-value parameters passed to upstream cloud SDKs.",
			},
		},
	}
}

func (r *IAMPolicyBindingResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clientManager = req.ProviderData
}

func (r *IAMPolicyBindingResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan IAMPolicyBindingModel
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
	if !plan.ConditionExpression.IsNull() && !plan.ConditionExpression.IsUnknown() && plan.ConditionExpression.ValueString() != "" {
		extraAttrs["condition_expression"] = plan.ConditionExpression.ValueString()
	}
	res, err := adapters.CreateCloudResource(ctx, providerType, "iam_policy_binding", plan.BindingName.ValueString(), reg, buildResourceExtraAttrs(r.clientManager, providerType, plan.ExtraConfig, extraAttrs))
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

func (r *IAMPolicyBindingResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state IAMPolicyBindingModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !readResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "iam_policy_binding", state.BindingName.ValueString(), state.ExtraConfig, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *IAMPolicyBindingResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan IAMPolicyBindingModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	extraAttrs := make(map[string]interface{}, 1)
	if !plan.ConditionExpression.IsNull() && !plan.ConditionExpression.IsUnknown() && plan.ConditionExpression.ValueString() != "" {
		extraAttrs["condition_expression"] = plan.ConditionExpression.ValueString()
	}
	if !updateResourceLifecycle(ctx, r.clientManager, plan.ProviderType, plan.Region, "iam_policy_binding", plan.BindingName.ValueString(), plan.ExtraConfig, extraAttrs, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IAMPolicyBindingResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state IAMPolicyBindingModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "iam_policy_binding", state.BindingName.ValueString(), state.ExtraConfig, resp)
}

func (r *IAMPolicyBindingResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
