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

var _ resource.Resource = &CronJobResource{}
var _ resource.ResourceWithImportState = &CronJobResource{}

type CronJobResource struct {
	clientManager interface{}
}

type CronJobModel struct {
	ID             types.String `tfsdk:"id"`
	JobName        types.String `tfsdk:"job_name"`
	ProviderType   types.String `tfsdk:"provider_type"`
	Region         types.String `tfsdk:"region"`
	ScheduleCron   types.String `tfsdk:"schedule_cron"`
	TargetEndpoint types.String `tfsdk:"target_endpoint"`
	HTTPMethod     types.String `tfsdk:"http_method"`
	Payload        types.String `tfsdk:"payload"`
	Timezone       types.String `tfsdk:"timezone"`
	ExtraConfig    types.Map    `tfsdk:"extra_config"`
}

func NewCronJobResource() resource.Resource {
	return &CronJobResource{}
}

func (r *CronJobResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cron_job"
}

func (r *CronJobResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Multi-Cloud Scheduled Cron Job resource supporting AWS EventBridge Scheduler, GCP Cloud Scheduler, and Azure Container Apps Jobs.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"job_name": schema.StringAttribute{
				Required:    true,
				Description: "Unique identifier name for the cron_job resource.",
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
			"schedule_cron": schema.StringAttribute{
				Required:    true,
				Description: "Cron schedule expression (e.g., '0 */6 * * *').",
			},
			"target_endpoint": schema.StringAttribute{
				Required:    true,
				Description: "Target HTTPS webhook, queue ARN, or serverless function URI.",
			},
			"http_method": schema.StringAttribute{
				Optional:    true,
				Description: "HTTP method for webhook invocations ('POST', 'GET', 'PUT').",
			},
			"payload": schema.StringAttribute{
				Optional:    true,
				Description: "Optional JSON request body delivered on trigger.",
			},
			"timezone": schema.StringAttribute{
				Optional:    true,
				Description: "IANA timezone name (e.g., 'UTC', 'America/Chicago').",
			},
			"extra_config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Cloud-specific escape hatch key-value parameters passed to upstream cloud SDKs.",
			},
		},
	}
}

func (r *CronJobResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clientManager = req.ProviderData
}

func (r *CronJobResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CronJobModel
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
	if !plan.Payload.IsNull() && !plan.Payload.IsUnknown() && plan.Payload.ValueString() != "" {
		extraAttrs["payload"] = plan.Payload.ValueString()
	}
	res, err := adapters.CreateCloudResource(ctx, providerType, "cron_job", plan.JobName.ValueString(), reg, buildResourceExtraAttrs(r.clientManager, providerType, plan.ExtraConfig, extraAttrs))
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

func (r *CronJobResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CronJobModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !readResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "cron_job", state.JobName.ValueString(), state.ExtraConfig, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *CronJobResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CronJobModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	extraAttrs := make(map[string]interface{}, 1)
	if !plan.Payload.IsNull() && !plan.Payload.IsUnknown() && plan.Payload.ValueString() != "" {
		extraAttrs["payload"] = plan.Payload.ValueString()
	}
	if !updateResourceLifecycle(ctx, r.clientManager, plan.ProviderType, plan.Region, "cron_job", plan.JobName.ValueString(), plan.ExtraConfig, extraAttrs, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *CronJobResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CronJobModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "cron_job", state.JobName.ValueString(), state.ExtraConfig, resp)
}

func (r *CronJobResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
