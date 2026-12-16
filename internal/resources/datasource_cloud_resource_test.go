package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

func TestCloudResourceDataSourceMetadataAndSchema(t *testing.T) {
	ctx := context.Background()
	ds := NewCloudResourceDataSource().(*CloudResourceDataSource)

	metaReq := datasource.MetadataRequest{ProviderTypeName: "multicloud"}
	metaResp := &datasource.MetadataResponse{}
	ds.Metadata(ctx, metaReq, metaResp)

	if metaResp.TypeName != "multicloud_resource" {
		t.Errorf("expected TypeName 'multicloud_resource', got '%s'", metaResp.TypeName)
	}

	schemaReq := datasource.SchemaRequest{}
	schemaResp := &datasource.SchemaResponse{}
	ds.Schema(ctx, schemaReq, schemaResp)

	for _, attr := range []string{"id", "name", "provider_type", "resource_type", "region", "status"} {
		if _, ok := schemaResp.Schema.Attributes[attr]; !ok {
			t.Errorf("multicloud_resource data source missing expected attribute '%s'", attr)
		}
	}

	confReq := datasource.ConfigureRequest{ProviderData: nil}
	confResp := &datasource.ConfigureResponse{}
	ds.Configure(ctx, confReq, confResp)
	if confResp.Diagnostics.HasError() {
		t.Errorf("unexpected error configuring CloudResourceDataSource: %v", confResp.Diagnostics)
	}
}

func TestCostEstimateDataSourceMetadataAndSchema(t *testing.T) {
	ctx := context.Background()
	ds := NewCostEstimateDataSource().(*CostEstimateDataSource)

	metaReq := datasource.MetadataRequest{ProviderTypeName: "multicloud"}
	metaResp := &datasource.MetadataResponse{}
	ds.Metadata(ctx, metaReq, metaResp)

	if metaResp.TypeName != "multicloud_cost_estimate" {
		t.Errorf("expected TypeName 'multicloud_cost_estimate', got '%s'", metaResp.TypeName)
	}

	schemaReq := datasource.SchemaRequest{}
	schemaResp := &datasource.SchemaResponse{}
	ds.Schema(ctx, schemaReq, schemaResp)

	for _, attr := range []string{"id", "provider_type", "resource_type", "size_tier", "monthly_cost_usd", "suggested_tier", "estimated_saving_usd"} {
		if _, ok := schemaResp.Schema.Attributes[attr]; !ok {
			t.Errorf("multicloud_cost_estimate data source missing expected attribute '%s'", attr)
		}
	}
}

func TestAllUnifiedDataSourcesMetadataAndSchema(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		expectedType string
		factory      func() datasource.DataSource
		attrs        []string
	}{
		{"multicloud_resource", NewCloudResourceDataSource, []string{"id", "name", "provider_type", "resource_type", "region", "status"}},
		{"multicloud_cost_estimate", NewCostEstimateDataSource, []string{"id", "provider_type", "resource_type", "monthly_cost_usd", "suggested_tier"}},
		{"multicloud_region_map", NewRegionMapDataSource, []string{"id", "logical_region", "aws_region", "gcp_region", "azure_region", "aws_zones", "gcp_zones", "azure_zones"}},
		{"multicloud_instance_types", NewInstanceTypesDataSource, []string{"id", "provider_type", "min_vcpus", "min_memory_gb", "architecture", "recommended_type", "instance_types", "monthly_cost_usd"}},
		{"multicloud_compliance_audit", NewComplianceAuditDataSource, []string{"id", "provider_type", "resource_type", "resource_name", "is_public", "encryption_enabled", "rego_policy", "compliant", "finding_count", "findings"}},
		{"multicloud_kms_compliance", NewKMSComplianceDataSource, []string{"id", "provider_type", "resource_name", "kms_key_arn", "rotation_enabled", "compliant", "is_cmk", "violation"}},
		{"multicloud_secret_value", NewSecretValueDataSource, []string{"id", "provider_type", "secret_name", "region", "version_id", "secret_value", "status"}},
		{"multicloud_ip_ranges", NewIPRangesDataSource, []string{"id", "provider_type", "region", "service", "cidr_blocks", "ipv6_cidr_blocks"}},
		{"multicloud_availability_zones", NewAvailabilityZonesDataSource, []string{"id", "provider_type", "region", "zones", "zone_count"}},
		{"multicloud_carbon_estimate", NewCarbonEstimateDataSource, []string{"id", "provider_type", "region", "resource_type", "grid_carbon_intensity", "estimated_monthly_kg_co2", "renewable_energy_pct", "greener_region_suggestion"}},
	}

	for _, tc := range cases {
		t.Run(tc.expectedType, func(t *testing.T) {
			ds := tc.factory()
			metaResp := &datasource.MetadataResponse{}
			ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "multicloud"}, metaResp)
			if metaResp.TypeName != tc.expectedType {
				t.Errorf("Metadata TypeName = %q; want %q", metaResp.TypeName, tc.expectedType)
			}
			schemaResp := &datasource.SchemaResponse{}
			ds.Schema(ctx, datasource.SchemaRequest{}, schemaResp)
			for _, attr := range tc.attrs {
				if _, ok := schemaResp.Schema.Attributes[attr]; !ok {
					t.Errorf("%s missing expected attribute %q", tc.expectedType, attr)
				}
			}
			if tc.expectedType == "multicloud_secret_value" {
				if !schemaResp.Schema.Attributes["secret_value"].IsSensitive() {
					t.Errorf("multicloud_secret_value.secret_value must be marked Sensitive")
				}
			}
		})
	}

	// Verify helper resolution logic
	if z := zonesForCloudRegion("aws", "us-west-2"); len(z) != 3 || z[0] != "us-west-2a" {
		t.Errorf("unexpected AWS zones: %v", z)
	}
	if z := zonesForCloudRegion("gcp", "us-central1"); len(z) != 3 || z[0] != "us-central1-a" {
		t.Errorf("unexpected GCP zones: %v", z)
	}
	if z := zonesForCloudRegion("azure", "eastus"); len(z) != 3 || z[0] != "eastus-1" {
		t.Errorf("unexpected Azure zones: %v", z)
	}
	if v4, v6 := resolveCloudIPRanges("aws", "storage"); len(v4) == 0 || len(v6) == 0 {
		t.Errorf("expected non-empty IPv4 and IPv6 ranges for aws storage")
	}
}
