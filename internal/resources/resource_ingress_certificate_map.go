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

var _ resource.Resource = &IngressCertificateMapResource{}
var _ resource.ResourceWithImportState = &IngressCertificateMapResource{}

type IngressCertificateMapResource struct {
	clientManager interface{}
}

type IngressCertificateMapModel struct {
	ID             types.String `tfsdk:"id"`
	MapName        types.String `tfsdk:"map_name"`
	ProviderType   types.String `tfsdk:"provider_type"`
	Region         types.String `tfsdk:"region"`
	Hostname       types.String `tfsdk:"hostname"`
	CertificateID  types.String `tfsdk:"certificate_id"`
	LoadBalancerID types.String `tfsdk:"load_balancer_id"`
	MinTLSVersion  types.String `tfsdk:"min_tls_version"`
	ExtraConfig    types.Map    `tfsdk:"extra_config"`
}

func NewIngressCertificateMapResource() resource.Resource {
	return &IngressCertificateMapResource{}
}

func (r *IngressCertificateMapResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ingress_certificate_map"
}

func (r *IngressCertificateMapResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Multi-Cloud Ingress TLS Certificate Mapping resource supporting AWS ALB Listener Certificates, GCP Certificate Manager Maps, and Azure Front Door/App Gateway TLS Bindings.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"map_name": schema.StringAttribute{
				Required:    true,
				Description: "Unique identifier name for the ingress_certificate_map resource.",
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
			"hostname": schema.StringAttribute{
				Required:    true,
				Description: "FQDN hostname matched via SNI (e.g., 'api.example.com').",
			},
			"certificate_id": schema.StringAttribute{
				Required:    true,
				Description: "Managed TLS certificate ID or ARN.",
			},
			"load_balancer_id": schema.StringAttribute{
				Required:    true,
				Description: "Target load balancer or CDN edge listener ID.",
			},
			"min_tls_version": schema.StringAttribute{
				Optional:    true,
				Description: "Minimum enforced TLS protocol version (e.g., 'TLSv1.2' or 'TLSv1.3').",
			},
			"extra_config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Cloud-specific escape hatch key-value parameters passed to upstream cloud SDKs.",
			},
		},
	}
}

func (r *IngressCertificateMapResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.clientManager = req.ProviderData
}

func (r *IngressCertificateMapResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan IngressCertificateMapModel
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
	res, err := adapters.CreateCloudResource(ctx, providerType, "ingress_certificate_map", plan.MapName.ValueString(), reg, buildResourceExtraAttrs(r.clientManager, providerType, plan.ExtraConfig, nil))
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

func (r *IngressCertificateMapResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state IngressCertificateMapModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !readResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "ingress_certificate_map", state.MapName.ValueString(), state.ExtraConfig, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *IngressCertificateMapResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan IngressCertificateMapModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !updateResourceLifecycle(ctx, r.clientManager, plan.ProviderType, plan.Region, "ingress_certificate_map", plan.MapName.ValueString(), plan.ExtraConfig, nil, resp) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IngressCertificateMapResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state IngressCertificateMapModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteResourceLifecycle(ctx, r.clientManager, state.ProviderType, state.Region, "ingress_certificate_map", state.MapName.ValueString(), state.ExtraConfig, resp)
}

func (r *IngressCertificateMapResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
