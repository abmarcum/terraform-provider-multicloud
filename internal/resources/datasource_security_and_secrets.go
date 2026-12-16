package resources

import (
	"context"
	"strings"

	"github.com/abmarcum/multi-cloud-provider/internal/cloud/adapters"
	"github.com/abmarcum/multi-cloud-provider/internal/cloud/security"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource = &ComplianceAuditDataSource{}
	_ datasource.DataSource = &KMSComplianceDataSource{}
	_ datasource.DataSource = &SecretValueDataSource{}
)

// ComplianceAuditDataSource evaluates CIS Benchmarks, built-in security policies, and optional OPA Rego rules.
type ComplianceAuditDataSource struct{}

type ComplianceAuditDataSourceModel struct {
	ID                types.String `tfsdk:"id"`
	ProviderType      types.String `tfsdk:"provider_type"`
	ResourceType      types.String `tfsdk:"resource_type"`
	ResourceName      types.String `tfsdk:"resource_name"`
	IsPublic          types.Bool   `tfsdk:"is_public"`
	EncryptionEnabled types.Bool   `tfsdk:"encryption_enabled"`
	RegoPolicy        types.String `tfsdk:"rego_policy"`
	Compliant         types.Bool   `tfsdk:"compliant"`
	FindingCount      types.Int64  `tfsdk:"finding_count"`
	Findings          types.List   `tfsdk:"findings"`
}

func NewComplianceAuditDataSource() datasource.DataSource {
	return &ComplianceAuditDataSource{}
}

func (d *ComplianceAuditDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_compliance_audit"
}

func (d *ComplianceAuditDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Evaluates a unified resource configuration against CIS Benchmarks, SOC 2 controls, built-in security policies, and optional inline OPA Rego rules.",
		Attributes: map[string]schema.Attribute{
			"id":                 schema.StringAttribute{Computed: true, Description: "Unique identifier for the compliance audit evaluation."},
			"provider_type":      schema.StringAttribute{Required: true, Description: "Target cloud provider ('aws', 'gcp', or 'azure')."},
			"resource_type":      schema.StringAttribute{Required: true, Description: "Unified resource type (e.g., 'storage_bucket', 'db_instance')."},
			"resource_name":      schema.StringAttribute{Required: true, Description: "Name of the resource being audited."},
			"is_public":          schema.BoolAttribute{Optional: true, Description: "Whether the resource is publicly accessible."},
			"encryption_enabled": schema.BoolAttribute{Optional: true, Description: "Whether encryption at rest is enabled."},
			"rego_policy":        schema.StringAttribute{Optional: true, Description: "Optional named OPA rule or inline Rego module to evaluate."},
			"compliant":          schema.BoolAttribute{Computed: true, Description: "True when zero security/compliance findings are detected."},
			"finding_count":      schema.Int64Attribute{Computed: true, Description: "Number of compliance findings returned."},
			"findings":           schema.ListAttribute{ElementType: types.StringType, Computed: true, Description: "List of human-readable compliance violation messages."},
		},
	}
}

func (d *ComplianceAuditDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data ComplianceAuditDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pType := strings.ToLower(strings.TrimSpace(data.ProviderType.ValueString()))
	rType := strings.ToLower(strings.TrimSpace(data.ResourceType.ValueString()))
	rName := data.ResourceName.ValueString()

	isPublic := false
	if !data.IsPublic.IsNull() && !data.IsPublic.IsUnknown() {
		isPublic = data.IsPublic.ValueBool()
	}
	encEnabled := true
	if !data.EncryptionEnabled.IsNull() && !data.EncryptionEnabled.IsUnknown() {
		encEnabled = data.EncryptionEnabled.ValueBool()
	}

	var messages []string
	for _, f := range security.AuditResource(pType, rType, rName, isPublic, encEnabled) {
		messages = append(messages, f.RuleID+": "+f.Message)
	}

	policyAttrs := map[string]interface{}{
		"is_public":           isPublic,
		"publicly_accessible": isPublic,
		"encryption_enabled":  encEnabled,
	}
	for _, v := range security.ValidatePolicy(rType, rName, policyAttrs) {
		messages = append(messages, v.RuleName+": "+v.Message)
	}

	if !data.RegoPolicy.IsNull() && !data.RegoPolicy.IsUnknown() && strings.TrimSpace(data.RegoPolicy.ValueString()) != "" {
		opaRes := security.EvaluateOPARegoPolicyWithAttrs(pType, rType, rName, data.RegoPolicy.ValueString(), policyAttrs)
		if !opaRes.Passed {
			messages = append(messages, opaRes.Violation)
		}
	}

	findingsList, diags := types.ListValueFrom(ctx, types.StringType, messages)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue("audit/" + pType + "/" + rType + "/" + rName)
	data.Compliant = types.BoolValue(len(messages) == 0)
	data.FindingCount = types.Int64Value(int64(len(messages)))
	data.Findings = findingsList
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// KMSComplianceDataSource validates customer-managed KMS key usage and 90-day automated rotation.
type KMSComplianceDataSource struct{}

type KMSComplianceDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	ProviderType    types.String `tfsdk:"provider_type"`
	ResourceName    types.String `tfsdk:"resource_name"`
	KMSKeyARN       types.String `tfsdk:"kms_key_arn"`
	RotationEnabled types.Bool   `tfsdk:"rotation_enabled"`
	Compliant       types.Bool   `tfsdk:"compliant"`
	IsCMK           types.Bool   `tfsdk:"is_cmk"`
	Violation       types.String `tfsdk:"violation"`
}

func NewKMSComplianceDataSource() datasource.DataSource {
	return &KMSComplianceDataSource{}
}

func (d *KMSComplianceDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kms_compliance"
}

func (d *KMSComplianceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Validates Customer-Managed KMS Key (CMK) usage and automated 90-day key rotation compliance across AWS KMS, GCP Cloud KMS, and Azure Key Vault.",
		Attributes: map[string]schema.Attribute{
			"id":               schema.StringAttribute{Computed: true, Description: "Unique identifier for the KMS compliance check."},
			"provider_type":    schema.StringAttribute{Required: true, Description: "Target cloud provider ('aws', 'gcp', or 'azure')."},
			"resource_name":    schema.StringAttribute{Required: true, Description: "Target resource name being verified."},
			"kms_key_arn":      schema.StringAttribute{Optional: true, Description: "Customer-managed KMS key ARN or resource URI."},
			"rotation_enabled": schema.BoolAttribute{Optional: true, Description: "Whether 90-day automated KMS key rotation is enabled."},
			"compliant":        schema.BoolAttribute{Computed: true, Description: "True if using a CMK with automated rotation enabled."},
			"is_cmk":           schema.BoolAttribute{Computed: true, Description: "True if a customer-managed key ARN/URI was supplied."},
			"violation":        schema.StringAttribute{Computed: true, Description: "Compliance violation message, or empty string when compliant."},
		},
	}
}

func (d *KMSComplianceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data KMSComplianceDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pType := strings.ToLower(strings.TrimSpace(data.ProviderType.ValueString()))
	rName := data.ResourceName.ValueString()
	keyARN := ""
	if !data.KMSKeyARN.IsNull() && !data.KMSKeyARN.IsUnknown() {
		keyARN = strings.TrimSpace(data.KMSKeyARN.ValueString())
	}
	rotEnabled := false
	if !data.RotationEnabled.IsNull() && !data.RotationEnabled.IsUnknown() {
		rotEnabled = data.RotationEnabled.ValueBool()
	}

	res := security.VerifyKMSCompliance(pType, rName, keyARN, rotEnabled)
	data.ID = types.StringValue("kms-compliance/" + pType + "/" + rName)
	data.Compliant = types.BoolValue(res.Violation == "")
	data.IsCMK = types.BoolValue(res.IsCMK)
	data.Violation = types.StringValue(res.Violation)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// SecretValueDataSource reads a secret version across AWS Secrets Manager, GCP Secret Manager, and Azure Key Vault.
type SecretValueDataSource struct {
	clientManager interface{}
}

type SecretValueDataSourceModel struct {
	ID           types.String `tfsdk:"id"`
	ProviderType types.String `tfsdk:"provider_type"`
	SecretName   types.String `tfsdk:"secret_name"`
	Region       types.String `tfsdk:"region"`
	VersionID    types.String `tfsdk:"version_id"`
	SecretValue  types.String `tfsdk:"secret_value"`
	Status       types.String `tfsdk:"status"`
}

func NewSecretValueDataSource() datasource.DataSource {
	return &SecretValueDataSource{}
}

func (d *SecretValueDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_secret_value"
}

func (d *SecretValueDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a secret value from AWS Secrets Manager, GCP Secret Manager, or Azure Key Vault with Terraform sensitive state protection.",
		Attributes: map[string]schema.Attribute{
			"id":            schema.StringAttribute{Computed: true, Description: "Cloud-native identifier of the secret."},
			"provider_type": schema.StringAttribute{Required: true, Description: "Target cloud provider ('aws', 'gcp', or 'azure')."},
			"secret_name":   schema.StringAttribute{Required: true, Description: "Name or identifier of the secret to fetch."},
			"region":        schema.StringAttribute{Optional: true, Computed: true, Description: "Target cloud region."},
			"version_id":    schema.StringAttribute{Optional: true, Computed: true, Description: "Secret version identifier (defaults to 'latest')."},
			"secret_value":  schema.StringAttribute{Computed: true, Sensitive: true, Description: "Retrieved secret payload (marked Sensitive)."},
			"status":        schema.StringAttribute{Computed: true, Description: "Lifecycle status of the secret."},
		},
	}
}

func (d *SecretValueDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	d.clientManager = req.ProviderData
}

func (d *SecretValueDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data SecretValueDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pType, reg := resolveProviderAndRegion(data.ProviderType, data.Region, d.clientManager)
	ver := "latest"
	if !data.VersionID.IsNull() && !data.VersionID.IsUnknown() && strings.TrimSpace(data.VersionID.ValueString()) != "" {
		ver = strings.TrimSpace(data.VersionID.ValueString())
	}

	attrs := buildResourceExtraAttrs(d.clientManager, pType, types.MapNull(types.StringType), map[string]interface{}{
		"version_id": ver,
	})
	res, err := adapters.ReadCloudResourceWithAttrs(ctx, pType, "secret", data.SecretName.ValueString(), reg, attrs)
	if err != nil {
		resp.Diagnostics.AddError("Cloud Secret Read Error", err.Error())
		return
	}

	secretVal := ""
	for _, k := range []string{"secret_value", "SecretString", "value"} {
		if s, ok := res.Attributes[k].(string); ok && s != "" {
			secretVal = s
			break
		}
	}

	data.ID = types.StringValue(res.ID)
	data.Region = types.StringValue(reg)
	data.VersionID = types.StringValue(ver)
	data.SecretValue = types.StringValue(secretVal)
	data.Status = types.StringValue(res.Status)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
