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

var _ resource.Resource = &DBReadReplicaResource{}
var _ resource.ResourceWithImportState = &DBReadReplicaResource{}

type DBReadReplicaResource struct {
	clientManager interface{}
}

type DBReadReplicaModel struct {
	ID                 types.String `tfsdk:"id"`
	ReplicaName        types.String `tfsdk:"replica_name"`
	ProviderType       types.String `tfsdk:"provider_type"`
	Region             types.String `tfsdk:"region"`
	SourceDBID         types.String `tfsdk:"source_db_id"`
	SizeTier           types.String `tfsdk:"size_tier"`
	PubliclyAccessible types.Bool   `tfsdk:"publicly_accessible"`
	KMSKeyID           types.String `tfsdk:"kms_key_id"`
	ExtraConfig        types.Map    `tfsdk:"extra_config"`
}

func NewDBReadReplicaResource() resource.Resource {
	return &DBReadReplicaResource{}
}

func (r *DBReadReplicaResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_db_read_replica"
}

func (r *DBReadReplicaResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Multi-Cloud Relational Database Read Replica resource supporting AWS RDS Read Replicas, GCP Cloud SQL Read Replicas, and Azure Flexible Server Replicas.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"replica_name": schema.StringAttribute{
				Required:    true,
				Description: "Unique identifier name for the db_read_replica resource.",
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
			"source_db_id": schema.StringAttribute{
				Required:    true,
				Description: "Identifier or ARN of the primary relational database instance.",
			},
			"size_tier": schema.StringAttribute{
				Optional:    true,
				Description: "Compute size tier ('small', 'medium', 'large').",
			},
			"publicly_accessible": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether the read replica allows public network access (blocked by policy when true).",
			},
			"kms_key_id": schema.StringAttribute{
				Optional:    true,
				Description: "Customer-managed KMS key ID for replica storage encryption.",
			},
			"extra_config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Cloud-specific escape hatch key-value parameters passed to upstream cloud SDKs.",
			},
		},
	}
}

func (r *DBReadReplicaResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clientManager = req.ProviderData
}

func (r *DBReadReplicaResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DBReadReplicaModel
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
	if !plan.PubliclyAccessible.IsNull() && !plan.PubliclyAccessible.IsUnknown() {
		extraAttrs["publicly_accessible"] = plan.PubliclyAccessible.ValueBool()
	}
	if !plan.KMSKeyID.IsNull() && !plan.KMSKeyID.IsUnknown() && plan.KMSKeyID.ValueString() != "" {
		extraAttrs["kms_key_id"] = plan.KMSKeyID.ValueString()
	}
	res, err := adapters.CreateCloudResource(ctx, providerType, "db_read_replica", plan.ReplicaName.ValueString(), reg, buildResourceExtraAttrs(r.clientManager, providerType, plan.ExtraConfig, extraAttrs))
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

func (r *DBReadReplicaResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DBReadReplicaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !readResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "db_read_replica", state.ReplicaName.ValueString(), state.ExtraConfig, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *DBReadReplicaResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DBReadReplicaModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	extraAttrs := make(map[string]interface{}, 2)
	if !plan.PubliclyAccessible.IsNull() && !plan.PubliclyAccessible.IsUnknown() {
		extraAttrs["publicly_accessible"] = plan.PubliclyAccessible.ValueBool()
	}
	if !plan.KMSKeyID.IsNull() && !plan.KMSKeyID.IsUnknown() && plan.KMSKeyID.ValueString() != "" {
		extraAttrs["kms_key_id"] = plan.KMSKeyID.ValueString()
	}
	if !updateResourceLifecycle(ctx, r.clientManager, plan.ProviderType, plan.Region, "db_read_replica", plan.ReplicaName.ValueString(), plan.ExtraConfig, extraAttrs, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DBReadReplicaResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DBReadReplicaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "db_read_replica", state.ReplicaName.ValueString(), state.ExtraConfig, resp)
}

func (r *DBReadReplicaResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
