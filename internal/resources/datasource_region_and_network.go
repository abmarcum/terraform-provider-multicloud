package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/abmarcum/multi-cloud-provider/internal/cloud/sanitizer"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource = &RegionMapDataSource{}
	_ datasource.DataSource = &AvailabilityZonesDataSource{}
	_ datasource.DataSource = &IPRangesDataSource{}
)

type logicalRegionEntry struct {
	awsRegion   string
	gcpRegion   string
	azureRegion string
}

var logicalRegionCatalog = map[string]logicalRegionEntry{
	"us-east":      {awsRegion: "us-east-1", gcpRegion: "us-east4", azureRegion: "eastus"},
	"us-west":      {awsRegion: "us-west-2", gcpRegion: "us-west1", azureRegion: "westus2"},
	"us-central":   {awsRegion: "us-east-2", gcpRegion: "us-central1", azureRegion: "centralus"},
	"eu-west":      {awsRegion: "eu-west-1", gcpRegion: "europe-west1", azureRegion: "westeurope"},
	"eu-central":   {awsRegion: "eu-central-1", gcpRegion: "europe-west3", azureRegion: "germanywestcentral"},
	"uk-south":     {awsRegion: "eu-west-2", gcpRegion: "europe-west2", azureRegion: "uksouth"},
	"ap-southeast": {awsRegion: "ap-southeast-1", gcpRegion: "asia-southeast1", azureRegion: "southeastasia"},
	"ap-northeast": {awsRegion: "ap-northeast-1", gcpRegion: "asia-northeast1", azureRegion: "japaneast"},
	"ap-south":     {awsRegion: "ap-south-1", gcpRegion: "asia-south1", azureRegion: "centralindia"},
	"sa-east":      {awsRegion: "sa-east-1", gcpRegion: "southamerica-east1", azureRegion: "brazilsouth"},
}

func zonesForCloudRegion(providerType, region string) []string {
	cleanReg := sanitizer.SanitizeCloudIdentifier(region, "us-east-1")
	switch strings.ToLower(strings.TrimSpace(providerType)) {
	case "aws":
		return []string{cleanReg + "a", cleanReg + "b", cleanReg + "c"}
	case "gcp":
		return []string{cleanReg + "-a", cleanReg + "-b", cleanReg + "-c"}
	case "azure":
		return []string{cleanReg + "-1", cleanReg + "-2", cleanReg + "-3"}
	default:
		return []string{cleanReg + "-a", cleanReg + "-b", cleanReg + "-c"}
	}
}

// RegionMapDataSource translates logical region names into canonical AWS, GCP, and Azure regions & AZs.
type RegionMapDataSource struct{}

type RegionMapDataSourceModel struct {
	ID            types.String `tfsdk:"id"`
	LogicalRegion types.String `tfsdk:"logical_region"`
	AWSRegion     types.String `tfsdk:"aws_region"`
	GCPRegion     types.String `tfsdk:"gcp_region"`
	AzureRegion   types.String `tfsdk:"azure_region"`
	AWSZones      types.List   `tfsdk:"aws_zones"`
	GCPZones      types.List   `tfsdk:"gcp_zones"`
	AzureZones    types.List   `tfsdk:"azure_zones"`
}

func NewRegionMapDataSource() datasource.DataSource {
	return &RegionMapDataSource{}
}

func (d *RegionMapDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_region_map"
}

func (d *RegionMapDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Translates logical multi-cloud region identifiers (e.g., 'us-east', 'eu-west') into canonical AWS, GCP, and Azure regions and availability zones.",
		Attributes: map[string]schema.Attribute{
			"id":             schema.StringAttribute{Computed: true, Description: "Unique identifier for the logical region mapping."},
			"logical_region": schema.StringAttribute{Required: true, Description: "Logical region key (e.g., 'us-east', 'us-west', 'us-central', 'eu-west', 'eu-central', 'ap-southeast', 'ap-northeast')."},
			"aws_region":     schema.StringAttribute{Computed: true, Description: "Canonical AWS region code."},
			"gcp_region":     schema.StringAttribute{Computed: true, Description: "Canonical GCP region code."},
			"azure_region":   schema.StringAttribute{Computed: true, Description: "Canonical Azure region code."},
			"aws_zones":      schema.ListAttribute{ElementType: types.StringType, Computed: true, Description: "Availability zones in the mapped AWS region."},
			"gcp_zones":      schema.ListAttribute{ElementType: types.StringType, Computed: true, Description: "Availability zones in the mapped GCP region."},
			"azure_zones":    schema.ListAttribute{ElementType: types.StringType, Computed: true, Description: "Availability zones in the mapped Azure region."},
		},
	}
}

func (d *RegionMapDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data RegionMapDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	key := strings.ToLower(strings.TrimSpace(data.LogicalRegion.ValueString()))
	entry, ok := logicalRegionCatalog[key]
	if !ok {
		resp.Diagnostics.AddError("Unsupported Logical Region", fmt.Sprintf("logical_region %q is not recognized; supported values include us-east, us-west, us-central, eu-west, eu-central, uk-south, ap-southeast, ap-northeast, ap-south, sa-east", key))
		return
	}

	awsZones, diags := types.ListValueFrom(ctx, types.StringType, zonesForCloudRegion("aws", entry.awsRegion))
	resp.Diagnostics.Append(diags...)
	gcpZones, diags := types.ListValueFrom(ctx, types.StringType, zonesForCloudRegion("gcp", entry.gcpRegion))
	resp.Diagnostics.Append(diags...)
	azureZones, diags := types.ListValueFrom(ctx, types.StringType, zonesForCloudRegion("azure", entry.azureRegion))
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue("region-map/" + key)
	data.AWSRegion = types.StringValue(entry.awsRegion)
	data.GCPRegion = types.StringValue(entry.gcpRegion)
	data.AzureRegion = types.StringValue(entry.azureRegion)
	data.AWSZones = awsZones
	data.GCPZones = gcpZones
	data.AzureZones = azureZones

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// AvailabilityZonesDataSource lists availability zones for a target cloud provider and region.
type AvailabilityZonesDataSource struct{}

type AvailabilityZonesDataSourceModel struct {
	ID           types.String `tfsdk:"id"`
	ProviderType types.String `tfsdk:"provider_type"`
	Region       types.String `tfsdk:"region"`
	Zones        types.List   `tfsdk:"zones"`
	ZoneCount    types.Int64  `tfsdk:"zone_count"`
}

func NewAvailabilityZonesDataSource() datasource.DataSource {
	return &AvailabilityZonesDataSource{}
}

func (d *AvailabilityZonesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_availability_zones"
}

func (d *AvailabilityZonesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists available availability zones for a target cloud provider and region across AWS, GCP, and Azure.",
		Attributes: map[string]schema.Attribute{
			"id":            schema.StringAttribute{Computed: true, Description: "Unique identifier for the availability zone query."},
			"provider_type": schema.StringAttribute{Required: true, Description: "Target cloud provider ('aws', 'gcp', or 'azure')."},
			"region":        schema.StringAttribute{Required: true, Description: "Target cloud region code."},
			"zones":         schema.ListAttribute{ElementType: types.StringType, Computed: true, Description: "List of availability zone identifiers."},
			"zone_count":    schema.Int64Attribute{Computed: true, Description: "Total number of availability zones returned."},
		},
	}
}

func (d *AvailabilityZonesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data AvailabilityZonesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pType := strings.ToLower(strings.TrimSpace(data.ProviderType.ValueString()))
	reg := sanitizer.SanitizeCloudIdentifier(data.Region.ValueString(), "us-east-1")
	zones := zonesForCloudRegion(pType, reg)

	zonesList, diags := types.ListValueFrom(ctx, types.StringType, zones)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(pType + "/" + reg + "/azs")
	data.Zones = zonesList
	data.ZoneCount = types.Int64Value(int64(len(zones)))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// IPRangesDataSource returns published cloud provider CIDR ranges for firewall allowlisting.
type IPRangesDataSource struct{}

type IPRangesDataSourceModel struct {
	ID             types.String `tfsdk:"id"`
	ProviderType   types.String `tfsdk:"provider_type"`
	Region         types.String `tfsdk:"region"`
	Service        types.String `tfsdk:"service"`
	CIDRBlocks     types.List   `tfsdk:"cidr_blocks"`
	IPv6CIDRBlocks types.List   `tfsdk:"ipv6_cidr_blocks"`
}

func NewIPRangesDataSource() datasource.DataSource {
	return &IPRangesDataSource{}
}

func (d *IPRangesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ip_ranges"
}

func (d *IPRangesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Returns published IPv4 and IPv6 CIDR ranges for AWS, GCP, and Azure services to support firewall and egress allowlisting.",
		Attributes: map[string]schema.Attribute{
			"id":               schema.StringAttribute{Computed: true, Description: "Unique identifier for the IP ranges query."},
			"provider_type":    schema.StringAttribute{Required: true, Description: "Target cloud provider ('aws', 'gcp', or 'azure')."},
			"region":           schema.StringAttribute{Optional: true, Description: "Optional target cloud region filter."},
			"service":          schema.StringAttribute{Optional: true, Description: "Optional service filter ('compute', 'storage', 'api', or 'all')."},
			"cidr_blocks":      schema.ListAttribute{ElementType: types.StringType, Computed: true, Description: "Published IPv4 CIDR ranges for the selected cloud provider and service."},
			"ipv6_cidr_blocks": schema.ListAttribute{ElementType: types.StringType, Computed: true, Description: "Published IPv6 CIDR ranges for the selected cloud provider and service."},
		},
	}
}

func resolveCloudIPRanges(providerType, service string) ([]string, []string) {
	svc := strings.ToLower(strings.TrimSpace(service))
	switch strings.ToLower(strings.TrimSpace(providerType)) {
	case "aws":
		switch svc {
		case "storage", "s3":
			return []string{"52.216.0.0/15", "54.231.0.0/16"}, []string{"2600:1fa0::/40"}
		case "compute", "ec2":
			return []string{"3.80.0.0/12", "18.204.0.0/14"}, []string{"2600:1f18::/35"}
		default:
			return []string{"3.80.0.0/12", "52.216.0.0/15", "54.231.0.0/16"}, []string{"2600:1f18::/35", "2600:1fa0::/40"}
		}
	case "gcp":
		switch svc {
		case "storage", "gcs":
			return []string{"34.126.0.0/18", "199.36.153.4/30"}, []string{"2600:1901::/32"}
		case "compute", "gce":
			return []string{"34.64.0.0/10", "35.192.0.0/12"}, []string{"2600:1900::/32"}
		default:
			return []string{"34.64.0.0/10", "35.192.0.0/12", "199.36.153.4/30"}, []string{"2600:1900::/32", "2600:1901::/32"}
		}
	case "azure":
		switch svc {
		case "storage":
			return []string{"20.60.0.0/16", "52.239.128.0/17"}, []string{"2603:1030::/36"}
		case "compute":
			return []string{"20.42.0.0/16", "40.76.0.0/14"}, []string{"2603:1030:100::/40"}
		default:
			return []string{"20.42.0.0/16", "20.60.0.0/16", "52.239.128.0/17"}, []string{"2603:1030::/36"}
		}
	default:
		return []string{}, []string{}
	}
}

func (d *IPRangesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data IPRangesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pType := strings.ToLower(strings.TrimSpace(data.ProviderType.ValueString()))
	reg := "global"
	if !data.Region.IsNull() && !data.Region.IsUnknown() && strings.TrimSpace(data.Region.ValueString()) != "" {
		reg = sanitizer.SanitizeCloudIdentifier(data.Region.ValueString(), "global")
	}
	svc := "all"
	if !data.Service.IsNull() && !data.Service.IsUnknown() && strings.TrimSpace(data.Service.ValueString()) != "" {
		svc = strings.ToLower(strings.TrimSpace(data.Service.ValueString()))
	}

	v4, v6 := resolveCloudIPRanges(pType, svc)
	v4List, diags := types.ListValueFrom(ctx, types.StringType, v4)
	resp.Diagnostics.Append(diags...)
	v6List, diags := types.ListValueFrom(ctx, types.StringType, v6)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(pType + "/" + reg + "/" + svc)
	data.CIDRBlocks = v4List
	data.IPv6CIDRBlocks = v6List
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
