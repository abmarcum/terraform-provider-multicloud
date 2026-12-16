package resources

import (
	"context"
	"math"
	"strings"

	"github.com/abmarcum/multi-cloud-provider/internal/cloud/pricing"
	"github.com/abmarcum/multi-cloud-provider/internal/cloud/sanitizer"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource = &InstanceTypesDataSource{}
	_ datasource.DataSource = &CarbonEstimateDataSource{}
)

type instanceTypeSpec struct {
	sku        string
	vcpus      int64
	memoryGB   int64
	arch       string
	monthlyUSD float64
}

var instanceTypeCatalog = map[string][]instanceTypeSpec{
	"aws": {
		{sku: "t3.micro", vcpus: 2, memoryGB: 1, arch: "x86_64", monthlyUSD: 15.20},
		{sku: "t3.medium", vcpus: 2, memoryGB: 4, arch: "x86_64", monthlyUSD: 30.40},
		{sku: "m6i.large", vcpus: 2, memoryGB: 8, arch: "x86_64", monthlyUSD: 70.08},
		{sku: "m6i.xlarge", vcpus: 4, memoryGB: 16, arch: "x86_64", monthlyUSD: 140.16},
		{sku: "m6i.2xlarge", vcpus: 8, memoryGB: 32, arch: "x86_64", monthlyUSD: 280.32},
		{sku: "t4g.small", vcpus: 2, memoryGB: 2, arch: "arm64", monthlyUSD: 12.26},
		{sku: "t4g.medium", vcpus: 2, memoryGB: 4, arch: "arm64", monthlyUSD: 24.53},
		{sku: "t4g.large", vcpus: 2, memoryGB: 8, arch: "arm64", monthlyUSD: 49.06},
		{sku: "m7g.xlarge", vcpus: 4, memoryGB: 16, arch: "arm64", monthlyUSD: 118.26},
		{sku: "g5.xlarge", vcpus: 4, memoryGB: 16, arch: "gpu", monthlyUSD: 734.38},
		{sku: "p5.48xlarge", vcpus: 192, memoryGB: 2048, arch: "gpu", monthlyUSD: 71773.60},
	},
	"gcp": {
		{sku: "e2-micro", vcpus: 2, memoryGB: 1, arch: "x86_64", monthlyUSD: 14.50},
		{sku: "e2-medium", vcpus: 2, memoryGB: 4, arch: "x86_64", monthlyUSD: 29.80},
		{sku: "n2-standard-2", vcpus: 2, memoryGB: 8, arch: "x86_64", monthlyUSD: 70.88},
		{sku: "n2-standard-4", vcpus: 4, memoryGB: 16, arch: "x86_64", monthlyUSD: 141.77},
		{sku: "n2-standard-8", vcpus: 8, memoryGB: 32, arch: "x86_64", monthlyUSD: 283.53},
		{sku: "t2a-standard-1", vcpus: 1, memoryGB: 4, arch: "arm64", monthlyUSD: 28.11},
		{sku: "t2a-standard-2", vcpus: 2, memoryGB: 8, arch: "arm64", monthlyUSD: 56.21},
		{sku: "t2a-standard-4", vcpus: 4, memoryGB: 16, arch: "arm64", monthlyUSD: 112.42},
		{sku: "g2-standard-4", vcpus: 4, memoryGB: 16, arch: "gpu", monthlyUSD: 516.84},
		{sku: "a3-highgpu-8g", vcpus: 208, memoryGB: 1872, arch: "gpu", monthlyUSD: 64240.00},
	},
	"azure": {
		{sku: "Standard_B1s", vcpus: 1, memoryGB: 1, arch: "x86_64", monthlyUSD: 14.80},
		{sku: "Standard_B2s", vcpus: 2, memoryGB: 4, arch: "x86_64", monthlyUSD: 30.10},
		{sku: "Standard_D2s_v5", vcpus: 2, memoryGB: 8, arch: "x86_64", monthlyUSD: 70.08},
		{sku: "Standard_D4s_v5", vcpus: 4, memoryGB: 16, arch: "x86_64", monthlyUSD: 140.16},
		{sku: "Standard_D8s_v5", vcpus: 8, memoryGB: 32, arch: "x86_64", monthlyUSD: 280.32},
		{sku: "Standard_D2ps_v5", vcpus: 2, memoryGB: 8, arch: "arm64", monthlyUSD: 56.21},
		{sku: "Standard_D4ps_v5", vcpus: 4, memoryGB: 16, arch: "arm64", monthlyUSD: 112.42},
		{sku: "Standard_NC4as_T4_v3", vcpus: 4, memoryGB: 28, arch: "gpu", monthlyUSD: 383.98},
		{sku: "Standard_ND96isr_H100_v5", vcpus: 96, memoryGB: 1900, arch: "gpu", monthlyUSD: 68620.00},
	},
}

// InstanceTypesDataSource resolves CPU/RAM/architecture criteria into native cloud compute SKUs.
type InstanceTypesDataSource struct{}

type InstanceTypesDataSourceModel struct {
	ID              types.String  `tfsdk:"id"`
	ProviderType    types.String  `tfsdk:"provider_type"`
	MinVCPUs        types.Int64   `tfsdk:"min_vcpus"`
	MinMemoryGB     types.Int64   `tfsdk:"min_memory_gb"`
	Architecture    types.String  `tfsdk:"architecture"`
	RecommendedType types.String  `tfsdk:"recommended_type"`
	InstanceTypes   types.List    `tfsdk:"instance_types"`
	MonthlyCostUSD  types.Float64 `tfsdk:"monthly_cost_usd"`
}

func NewInstanceTypesDataSource() datasource.DataSource {
	return &InstanceTypesDataSource{}
}

func (d *InstanceTypesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_instance_types"
}

func (d *InstanceTypesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Resolves vCPU, memory, and CPU/GPU architecture requirements into native AWS, GCP, and Azure instance type SKUs.",
		Attributes: map[string]schema.Attribute{
			"id":               schema.StringAttribute{Computed: true, Description: "Unique identifier for the instance type query."},
			"provider_type":    schema.StringAttribute{Required: true, Description: "Target cloud provider ('aws', 'gcp', or 'azure')."},
			"min_vcpus":        schema.Int64Attribute{Optional: true, Description: "Minimum required vCPU cores."},
			"min_memory_gb":    schema.Int64Attribute{Optional: true, Description: "Minimum required memory in GiB."},
			"architecture":     schema.StringAttribute{Optional: true, Description: "Target architecture ('x86_64', 'arm64', or 'gpu')."},
			"recommended_type": schema.StringAttribute{Computed: true, Description: "Lowest-cost matching instance SKU."},
			"instance_types":   schema.ListAttribute{ElementType: types.StringType, Computed: true, Description: "All matching native instance type SKUs."},
			"monthly_cost_usd": schema.Float64Attribute{Computed: true, Description: "Estimated monthly on-demand cost in USD for the recommended SKU."},
		},
	}
}

func (d *InstanceTypesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data InstanceTypesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pType := strings.ToLower(strings.TrimSpace(data.ProviderType.ValueString()))
	minVCPUs := int64(0)
	if !data.MinVCPUs.IsNull() && !data.MinVCPUs.IsUnknown() {
		minVCPUs = data.MinVCPUs.ValueInt64()
	}
	minMem := int64(0)
	if !data.MinMemoryGB.IsNull() && !data.MinMemoryGB.IsUnknown() {
		minMem = data.MinMemoryGB.ValueInt64()
	}
	arch := ""
	if !data.Architecture.IsNull() && !data.Architecture.IsUnknown() {
		arch = strings.ToLower(strings.TrimSpace(data.Architecture.ValueString()))
	}

	var matched []string
	var best instanceTypeSpec
	hasBest := false

	for _, spec := range instanceTypeCatalog[pType] {
		if spec.vcpus < minVCPUs || spec.memoryGB < minMem {
			continue
		}
		if arch != "" && spec.arch != arch {
			continue
		}
		matched = append(matched, spec.sku)
		if !hasBest || spec.monthlyUSD < best.monthlyUSD {
			best = spec
			hasBest = true
		}
	}

	listVal, diags := types.ListValueFrom(ctx, types.StringType, matched)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(pType + "/instance-types/" + arch)
	data.InstanceTypes = listVal
	if hasBest {
		data.RecommendedType = types.StringValue(best.sku)
		data.MonthlyCostUSD = types.Float64Value(best.monthlyUSD)
	} else {
		data.RecommendedType = types.StringValue("")
		data.MonthlyCostUSD = types.Float64Value(0)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

type carbonProfile struct {
	intensityGPerKWh float64
	renewablePct     float64
	greenerRegion    string
}

var regionalCarbonProfiles = map[string]carbonProfile{
	"us-west-2":       {intensityGPerKWh: 115, renewablePct: 86, greenerRegion: "eu-north-1"},
	"us-east-1":       {intensityGPerKWh: 379, renewablePct: 42, greenerRegion: "us-west-2"},
	"eu-north-1":      {intensityGPerKWh: 24, renewablePct: 98, greenerRegion: "eu-north-1"},
	"eu-west-1":       {intensityGPerKWh: 278, renewablePct: 58, greenerRegion: "eu-north-1"},
	"us-central1":     {intensityGPerKWh: 394, renewablePct: 52, greenerRegion: "northamerica-northeast1"},
	"us-west1":        {intensityGPerKWh: 89, renewablePct: 90, greenerRegion: "northamerica-northeast1"},
	"europe-north1":   {intensityGPerKWh: 55, renewablePct: 95, greenerRegion: "europe-north1"},
	"eastus":          {intensityGPerKWh: 368, renewablePct: 45, greenerRegion: "swedencentral"},
	"westus2":         {intensityGPerKWh: 120, renewablePct: 84, greenerRegion: "swedencentral"},
	"swedencentral":   {intensityGPerKWh: 19, renewablePct: 99, greenerRegion: "swedencentral"},
	"westeurope":      {intensityGPerKWh: 310, renewablePct: 60, greenerRegion: "swedencentral"},
	"ap-southeast-1":  {intensityGPerKWh: 408, renewablePct: 30, greenerRegion: "us-west-2"},
	"asia-southeast1": {intensityGPerKWh: 408, renewablePct: 32, greenerRegion: "us-west1"},
	"southeastasia":   {intensityGPerKWh: 408, renewablePct: 30, greenerRegion: "westus2"},
}

// CarbonEstimateDataSource calculates estimated monthly regional carbon emissions for GreenOps placement.
type CarbonEstimateDataSource struct{}

type CarbonEstimateDataSourceModel struct {
	ID                      types.String  `tfsdk:"id"`
	ProviderType            types.String  `tfsdk:"provider_type"`
	Region                  types.String  `tfsdk:"region"`
	ResourceType            types.String  `tfsdk:"resource_type"`
	SizeTier                types.String  `tfsdk:"size_tier"`
	GridCarbonIntensity     types.Float64 `tfsdk:"grid_carbon_intensity"`
	EstimatedMonthlyKgCO2   types.Float64 `tfsdk:"estimated_monthly_kg_co2"`
	RenewableEnergyPct      types.Float64 `tfsdk:"renewable_energy_pct"`
	GreenerRegionSuggestion types.String  `tfsdk:"greener_region_suggestion"`
}

func NewCarbonEstimateDataSource() datasource.DataSource {
	return &CarbonEstimateDataSource{}
}

func (d *CarbonEstimateDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_carbon_estimate"
}

func (d *CarbonEstimateDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Estimates monthly regional carbon emissions (kg CO2eq) and suggests lower-carbon cloud regions for GreenOps placement decisions.",
		Attributes: map[string]schema.Attribute{
			"id":                        schema.StringAttribute{Computed: true, Description: "Unique identifier for the carbon estimate query."},
			"provider_type":             schema.StringAttribute{Required: true, Description: "Target cloud provider ('aws', 'gcp', or 'azure')."},
			"region":                    schema.StringAttribute{Required: true, Description: "Target cloud region code."},
			"resource_type":             schema.StringAttribute{Required: true, Description: "Unified resource type (e.g., 'virtual_machine', 'gpu_cluster', 'db_instance')."},
			"size_tier":                 schema.StringAttribute{Optional: true, Description: "Workload size tier ('small', 'medium', 'large')."},
			"grid_carbon_intensity":     schema.Float64Attribute{Computed: true, Description: "Regional grid carbon intensity in gCO2eq/kWh."},
			"estimated_monthly_kg_co2":  schema.Float64Attribute{Computed: true, Description: "Estimated monthly operational emissions in kg CO2eq."},
			"renewable_energy_pct":      schema.Float64Attribute{Computed: true, Description: "Estimated regional renewable energy percentage (0-100)."},
			"greener_region_suggestion": schema.StringAttribute{Computed: true, Description: "Recommended lower-carbon region on the same cloud provider."},
		},
	}
}

func (d *CarbonEstimateDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data CarbonEstimateDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pType := strings.ToLower(strings.TrimSpace(data.ProviderType.ValueString()))
	reg := strings.ToLower(sanitizer.SanitizeCloudIdentifier(data.Region.ValueString(), "us-east-1"))
	rType := strings.ToLower(strings.TrimSpace(data.ResourceType.ValueString()))
	tier := "medium"
	if !data.SizeTier.IsNull() && !data.SizeTier.IsUnknown() && strings.TrimSpace(data.SizeTier.ValueString()) != "" {
		tier = strings.ToLower(strings.TrimSpace(data.SizeTier.ValueString()))
	}

	prof, ok := regionalCarbonProfiles[reg]
	if !ok {
		greener := "eu-north-1"
		if pType == "gcp" {
			greener = "europe-north1"
		} else if pType == "azure" {
			greener = "swedencentral"
		}
		prof = carbonProfile{intensityGPerKWh: 350, renewablePct: 45, greenerRegion: greener}
	}

	// Estimate monthly kWh proportionally to workload tier and baseline compute intensity.
	monthlyCost := pricing.EstimateOfflineMonthlyCost(pType, rType, tier)
	estimatedKWh := math.Max(5.0, monthlyCost*0.65)
	kgCO2 := math.Round((estimatedKWh*prof.intensityGPerKWh/1000.0)*100) / 100

	data.ID = types.StringValue(pType + "/" + reg + "/" + rType + "/" + tier)
	data.GridCarbonIntensity = types.Float64Value(prof.intensityGPerKWh)
	data.EstimatedMonthlyKgCO2 = types.Float64Value(kgCO2)
	data.RenewableEnergyPct = types.Float64Value(prof.renewablePct)
	data.GreenerRegionSuggestion = types.StringValue(prof.greenerRegion)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
