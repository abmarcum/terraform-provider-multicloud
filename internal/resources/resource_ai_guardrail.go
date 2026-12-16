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

var _ resource.Resource = &AIGuardrailResource{}
var _ resource.ResourceWithImportState = &AIGuardrailResource{}

type AIGuardrailResource struct {
	clientManager interface{}
}

type AIGuardrailModel struct {
	ID                    types.String `tfsdk:"id"`
	GuardrailName         types.String `tfsdk:"guardrail_name"`
	ProviderType          types.String `tfsdk:"provider_type"`
	Region                types.String `tfsdk:"region"`
	BlockedTopics         types.List   `tfsdk:"blocked_topics"`
	PIIRedactionEnabled   types.Bool   `tfsdk:"pii_redaction_enabled"`
	PromptInjectionShield types.Bool   `tfsdk:"prompt_injection_shield"`
	PolicyJSON            types.String `tfsdk:"policy_json"`
	ExtraConfig           types.Map    `tfsdk:"extra_config"`
}

func NewAIGuardrailResource() resource.Resource {
	return &AIGuardrailResource{}
}

func (r *AIGuardrailResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ai_guardrail"
}

func (r *AIGuardrailResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Multi-Cloud AI Safety Guardrail resource supporting AWS Bedrock Guardrails, GCP Model Armor Templates, and Azure AI Content Safety Policies.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"guardrail_name": schema.StringAttribute{
				Required:    true,
				Description: "Unique identifier name for the ai_guardrail resource.",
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
			"blocked_topics": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "List of restricted topic categories blocked from model inputs/outputs.",
			},
			"pii_redaction_enabled": schema.BoolAttribute{
				Optional:    true,
				Description: "Automatically mask PII in prompts and model completions.",
			},
			"prompt_injection_shield": schema.BoolAttribute{
				Optional:    true,
				Description: "Enable prompt-injection and jailbreak detection filters.",
			},
			"policy_json": schema.StringAttribute{
				Optional:    true,
				Description: "Optional custom content-filtering threshold policy JSON.",
			},
			"extra_config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Cloud-specific escape hatch key-value parameters passed to upstream cloud SDKs.",
			},
		},
	}
}

func (r *AIGuardrailResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clientManager = req.ProviderData
}

func (r *AIGuardrailResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AIGuardrailModel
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
	res, err := adapters.CreateCloudResource(ctx, providerType, "ai_guardrail", plan.GuardrailName.ValueString(), reg, buildResourceExtraAttrs(r.clientManager, providerType, plan.ExtraConfig, extraAttrs))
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
	if plan.BlockedTopics.IsUnknown() {
		plan.BlockedTopics = types.ListNull(types.StringType)
	}
	if plan.ExtraConfig.IsUnknown() {
		plan.ExtraConfig = types.MapNull(types.StringType)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *AIGuardrailResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AIGuardrailModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !readResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "ai_guardrail", state.GuardrailName.ValueString(), state.ExtraConfig, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *AIGuardrailResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AIGuardrailModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	extraAttrs := make(map[string]interface{}, 1)
	if !plan.PolicyJSON.IsNull() && !plan.PolicyJSON.IsUnknown() && plan.PolicyJSON.ValueString() != "" {
		extraAttrs["policy_json"] = plan.PolicyJSON.ValueString()
	}
	if !updateResourceLifecycle(ctx, r.clientManager, plan.ProviderType, plan.Region, "ai_guardrail", plan.GuardrailName.ValueString(), plan.ExtraConfig, extraAttrs, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *AIGuardrailResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AIGuardrailModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "ai_guardrail", state.GuardrailName.ValueString(), state.ExtraConfig, resp)
}

func (r *AIGuardrailResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
