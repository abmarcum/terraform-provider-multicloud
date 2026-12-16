package resources

import (
	"github.com/abmarcum/multi-cloud-provider/internal/cloud/adapters"
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &GraphQLAPIResource{}
var _ resource.ResourceWithImportState = &GraphQLAPIResource{}

type GraphQLAPIResource struct {
	clientManager interface{}
}

type GraphQLAPIModel struct {
	ID                 types.String `tfsdk:"id"`
	APIName            types.String `tfsdk:"api_name"`
	ProviderType       types.String `tfsdk:"provider_type"`
	AuthenticationType types.String `tfsdk:"authentication_type"`
	SchemaDefinition   types.String `tfsdk:"schema_definition"`
	Region             types.String `tfsdk:"region"`
	ExtraConfig        types.Map    `tfsdk:"extra_config"`
}

func NewGraphQLAPIResource() resource.Resource {
	return &GraphQLAPIResource{}
}

func (r *GraphQLAPIResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_graphql_api"
}

func (r *GraphQLAPIResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Multi-Cloud Managed GraphQL API Endpoint resource supporting AWS AppSync, GCP Apigee/Firebase Data Connect, and Azure APIM GraphQL.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"api_name": schema.StringAttribute{
				Required: true,
			},
			"provider_type": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"authentication_type": schema.StringAttribute{
				Optional: true,
			},
			"schema_definition": schema.StringAttribute{
				Optional: true,
			},
			"region": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"extra_config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
			},
		},
	}
}

func (r *GraphQLAPIResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clientManager = req.ProviderData
}

func (r *GraphQLAPIResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan GraphQLAPIModel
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
	if !plan.SchemaDefinition.IsNull() && !plan.SchemaDefinition.IsUnknown() && plan.SchemaDefinition.ValueString() != "" {
		extraAttrs["schema_definition"] = plan.SchemaDefinition.ValueString()
	}
	res, err := adapters.CreateCloudResource(ctx, providerType, "graphql_api", plan.APIName.ValueString(), reg, buildResourceExtraAttrs(r.clientManager, providerType, plan.ExtraConfig, extraAttrs))
	if err != nil {
		resp.Diagnostics.AddError("Cloud Provision Error", err.Error())
		return
	}
	plan.ID = types.StringValue(res.ID)
	if plan.APIName.IsUnknown() {
		if val, ok := res.Attributes["apiname"].(string); ok && val != "" {
			plan.APIName = types.StringValue(val)
		} else {
			plan.APIName = types.StringValue("default-apiname")
		}
	}
	if plan.ProviderType.IsUnknown() {
		if val, ok := res.Attributes["providertype"].(string); ok && val != "" {
			plan.ProviderType = types.StringValue(val)
		} else {
			plan.ProviderType = types.StringValue("default-providertype")
		}
	}
	if plan.AuthenticationType.IsUnknown() {
		if val, ok := res.Attributes["authenticationtype"].(string); ok && val != "" {
			plan.AuthenticationType = types.StringValue(val)
		} else {
			plan.AuthenticationType = types.StringValue("default-authenticationtype")
		}
	}
	if plan.SchemaDefinition.IsUnknown() {
		if val, ok := res.Attributes["schemadefinition"].(string); ok && val != "" {
			plan.SchemaDefinition = types.StringValue(val)
		} else {
			plan.SchemaDefinition = types.StringValue("default-schemadefinition")
		}
	}
	if plan.Region.IsUnknown() {
		if val, ok := res.Attributes["region"].(string); ok && val != "" {
			plan.Region = types.StringValue(val)
		} else {
			plan.Region = types.StringValue("default-region")
		}
	}
	if plan.ExtraConfig.IsUnknown() {
		plan.ExtraConfig = types.MapNull(types.StringType)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *GraphQLAPIResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state GraphQLAPIModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !readResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "graphql_api", state.APIName.ValueString(), state.ExtraConfig, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *GraphQLAPIResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan GraphQLAPIModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	extraAttrs := make(map[string]interface{}, 1)
	if !plan.SchemaDefinition.IsNull() && !plan.SchemaDefinition.IsUnknown() && plan.SchemaDefinition.ValueString() != "" {
		extraAttrs["schema_definition"] = plan.SchemaDefinition.ValueString()
	}
	if !updateResourceLifecycle(ctx, r.clientManager, plan.ProviderType, plan.Region, "graphql_api", plan.APIName.ValueString(), plan.ExtraConfig, extraAttrs, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *GraphQLAPIResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state GraphQLAPIModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "graphql_api", state.APIName.ValueString(), state.ExtraConfig, resp)
}

func (r *GraphQLAPIResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
