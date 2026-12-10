// Copyright 2020 Fortinet, Inc. All rights reserved.
package provider

import (
	"context"
	"fmt"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/sdkcore"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/validators/float64validatorwarning"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/validators/stringvalidatorwarning"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &datasourceSecuritySslSshProfile{}

func newDatasourceSecuritySslSshProfile() datasource.DataSource {
	return &datasourceSecuritySslSshProfile{}
}

type datasourceSecuritySslSshProfile struct {
	fortiClient  *FortiClient
	resourceName string
}

// datasourceSecuritySslSshProfileModel describes the datasource data model.
type datasourceSecuritySslSshProfileModel struct {
	PrimaryKey                          types.String                                                `tfsdk:"primary_key"`
	InspectionMode                      types.String                                                `tfsdk:"inspection_mode"`
	ProfileProtocolOptions              *datasourceSecuritySslSshProfileProfileProtocolOptionsModel `tfsdk:"profile_protocol_options"`
	CaCertificate                       *datasourceSecuritySslSshProfileCaCertificateModel          `tfsdk:"ca_certificate"`
	ExpiredCertificateAction            types.String                                                `tfsdk:"expired_certificate_action"`
	RevokedCertificateAction            types.String                                                `tfsdk:"revoked_certificate_action"`
	TimedOutValidationCertificateAction types.String                                                `tfsdk:"timed_out_validation_certificate_action"`
	ValidationFailedCertificateAction   types.String                                                `tfsdk:"validation_failed_certificate_action"`
	CertProbeFailure                    types.String                                                `tfsdk:"cert_probe_failure"`
	Quic                                types.String                                                `tfsdk:"quic"`
	HostExemptions                      []datasourceSecuritySslSshProfileHostExemptionsModel        `tfsdk:"host_exemptions"`
	UrlCategoryExemptions               []datasourceSecuritySslSshProfileUrlCategoryExemptionsModel `tfsdk:"url_category_exemptions"`
	Direction                           types.String                                                `tfsdk:"direction"`
}

func (r *datasourceSecuritySslSshProfile) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_security_ssl_ssh_profile"
}

func (r *datasourceSecuritySslSshProfile) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "SSL Inspection Profile Resource API V2 for FortiSASE.",
		Attributes: map[string]schema.Attribute{
			"primary_key": schema.StringAttribute{
				Required: true,
			},
			"inspection_mode": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("certificate-inspection", "no-inspection", "deep-inspection"),
				},
				Computed: true,
			},
			"expired_certificate_action": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("allow", "block"),
				},
				Computed: true,
			},
			"revoked_certificate_action": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("allow", "block"),
				},
				Computed: true,
			},
			"timed_out_validation_certificate_action": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("allow", "block"),
				},
				Computed: true,
			},
			"validation_failed_certificate_action": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("allow", "block"),
				},
				Computed: true,
			},
			"cert_probe_failure": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("allow", "block"),
				},
				Computed: true,
			},
			"quic": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("inspect", "bypass", "block"),
				},
				Computed: true,
			},
			"direction": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("internal", "internal-profiles", "outbound", "outbound-profiles"),
				},
				MarkdownDescription: "The direction of the target resource. `internal` and `outbound` are aliases of `internal-profiles` and `outbound-profiles`, matching the values returned in `$meta.direction`.\nSupported values: internal, internal-profiles, outbound, outbound-profiles.",
				Optional:            true,
			},
			"profile_protocol_options": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"unknown_content_encoding": schema.StringAttribute{
						Validators: []validator.String{
							stringvalidatorwarning.OneOf("block", "inspect", "bypass"),
						},
						Computed: true,
					},
					"oversized_action": schema.StringAttribute{
						Validators: []validator.String{
							stringvalidatorwarning.OneOf("allow", "block"),
						},
						Computed: true,
					},
					"compressed_limit": schema.Float64Attribute{
						Validators: []validator.Float64{
							float64validatorwarning.Between(10, 64),
						},
						Computed: true,
					},
					"uncompressed_limit": schema.Float64Attribute{
						Validators: []validator.Float64{
							float64validatorwarning.Between(10, 64),
						},
						Computed: true,
					},
				},
				Computed: true,
			},
			"ca_certificate": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"primary_key": schema.StringAttribute{
						Computed: true,
					},
					"datasource": schema.StringAttribute{
						Validators: []validator.String{
							stringvalidatorwarning.OneOf("system/certificate/ca-certificates"),
						},
						Computed: true,
					},
				},
				Computed: true,
			},
			"host_exemptions": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"primary_key": schema.StringAttribute{
							Computed: true,
						},
						"datasource": schema.StringAttribute{
							Validators: []validator.String{
								stringvalidatorwarning.OneOf("network/hosts", "network/host-groups"),
							},
							Computed: true,
						},
					},
				},
				Computed: true,
			},
			"url_category_exemptions": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"primary_key": schema.StringAttribute{
							Computed: true,
						},
						"datasource": schema.StringAttribute{
							Validators: []validator.String{
								stringvalidatorwarning.OneOf("security/fortiguard-categories", "security/fortiguard-local-categories"),
							},
							Computed: true,
						},
					},
				},
				Computed: true,
			},
		},
	}
}

func (r *datasourceSecuritySslSshProfile) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Always perform a nil check when handling ProviderData because Terraform
	// sets that data after it calls the ConfigureProvider RPC.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*FortiClient)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *FortiClient, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.fortiClient = client
	r.resourceName = "fortisase_security_ssl_ssh_profile"
}

func (r *datasourceSecuritySslSshProfile) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	diags := &resp.Diagnostics
	var data datasourceSecuritySslSshProfileModel

	// Read Terraform prior config data into the model
	diags.Append(req.Config.Get(ctx, &data)...)

	if diags.HasError() {
		return
	}

	mkey := data.PrimaryKey.ValueString()

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey
	input_model.URLParams = *(data.getURLObjectSecuritySslSshProfile(ctx, "read", diags))

	read_output, err := c.ReadSecuritySslSshProfile(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to read data source %s: %v", r.resourceName, err),
			getErrorDetail(&input_model, read_output),
		)
		return
	}

	diags.Append(data.refreshSecuritySslSshProfile(ctx, read_output)...)
	if diags.HasError() {
		return
	}

	diags.Append(resp.State.Set(ctx, &data)...)
}

func (m *datasourceSecuritySslSshProfileModel) refreshSecuritySslSshProfile(ctx context.Context, o map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	if o == nil {
		return diags
	}

	if v, ok := o["inspectionMode"]; ok {
		m.InspectionMode = parseStringValue(v)
	}

	if v, ok := o["profileProtocolOptions"]; ok {
		m.ProfileProtocolOptions = m.ProfileProtocolOptions.flattenSecuritySslSshProfileProfileProtocolOptions(ctx, v, &diags)
	}

	if v, ok := o["caCertificate"]; ok {
		m.CaCertificate = m.CaCertificate.flattenSecuritySslSshProfileCaCertificate(ctx, v, &diags)
	}

	if v, ok := o["expiredCertificateAction"]; ok {
		m.ExpiredCertificateAction = parseStringValue(v)
	}

	if v, ok := o["revokedCertificateAction"]; ok {
		m.RevokedCertificateAction = parseStringValue(v)
	}

	if v, ok := o["timedOutValidationCertificateAction"]; ok {
		m.TimedOutValidationCertificateAction = parseStringValue(v)
	}

	if v, ok := o["validationFailedCertificateAction"]; ok {
		m.ValidationFailedCertificateAction = parseStringValue(v)
	}

	if v, ok := o["certProbeFailure"]; ok {
		m.CertProbeFailure = parseStringValue(v)
	}

	if v, ok := o["quic"]; ok {
		m.Quic = parseStringValue(v)
	}

	if v, ok := o["hostExemptions"]; ok {
		m.HostExemptions = m.flattenSecuritySslSshProfileHostExemptionsList(ctx, v, &diags)
	}

	if v, ok := o["urlCategoryExemptions"]; ok {
		m.UrlCategoryExemptions = m.flattenSecuritySslSshProfileUrlCategoryExemptionsList(ctx, v, &diags)
	}

	return diags
}

func (data *datasourceSecuritySslSshProfileModel) getURLObjectSecuritySslSshProfile(ctx context.Context, ope string, diags *diag.Diagnostics) *map[string]interface{} {
	result := make(map[string]interface{})
	if !data.Direction.IsNull() && !data.Direction.IsUnknown() {
		diags.AddWarning("\"direction\" is deprecated and may be removed in future.",
			"It is recommended to recreate the resource without \"direction\" to avoid unexpected behavior in future.",
		)
		result["direction"] = data.Direction.ValueString()
	}

	if !data.PrimaryKey.IsNull() && !data.PrimaryKey.IsUnknown() {
		result["primaryKey"] = data.PrimaryKey.ValueString()
	}

	return &result
}

type datasourceSecuritySslSshProfileProfileProtocolOptionsModel struct {
	UnknownContentEncoding types.String  `tfsdk:"unknown_content_encoding"`
	OversizedAction        types.String  `tfsdk:"oversized_action"`
	CompressedLimit        types.Float64 `tfsdk:"compressed_limit"`
	UncompressedLimit      types.Float64 `tfsdk:"uncompressed_limit"`
}

type datasourceSecuritySslSshProfileCaCertificateModel struct {
	PrimaryKey types.String `tfsdk:"primary_key"`
	Datasource types.String `tfsdk:"datasource"`
}

type datasourceSecuritySslSshProfileHostExemptionsModel struct {
	PrimaryKey types.String `tfsdk:"primary_key"`
	Datasource types.String `tfsdk:"datasource"`
}

type datasourceSecuritySslSshProfileUrlCategoryExemptionsModel struct {
	PrimaryKey types.String `tfsdk:"primary_key"`
	Datasource types.String `tfsdk:"datasource"`
}

func (m *datasourceSecuritySslSshProfileProfileProtocolOptionsModel) flattenSecuritySslSshProfileProfileProtocolOptions(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceSecuritySslSshProfileProfileProtocolOptionsModel {
	if input == nil {
		return &datasourceSecuritySslSshProfileProfileProtocolOptionsModel{}
	}
	if m == nil {
		m = &datasourceSecuritySslSshProfileProfileProtocolOptionsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["unknownContentEncoding"]; ok {
		m.UnknownContentEncoding = parseStringValue(v)
	}

	if v, ok := o["oversizedAction"]; ok {
		m.OversizedAction = parseStringValue(v)
	}

	if v, ok := o["compressedLimit"]; ok {
		m.CompressedLimit = parseFloat64Value(v)
	}

	if v, ok := o["uncompressedLimit"]; ok {
		m.UncompressedLimit = parseFloat64Value(v)
	}

	return m
}

func (m *datasourceSecuritySslSshProfileCaCertificateModel) flattenSecuritySslSshProfileCaCertificate(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceSecuritySslSshProfileCaCertificateModel {
	if input == nil {
		return &datasourceSecuritySslSshProfileCaCertificateModel{}
	}
	if m == nil {
		m = &datasourceSecuritySslSshProfileCaCertificateModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["primaryKey"]; ok {
		m.PrimaryKey = parseStringValue(v)
	}

	if v, ok := o["datasource"]; ok {
		m.Datasource = parseStringValue(v)
	}

	return m
}

func (m *datasourceSecuritySslSshProfileHostExemptionsModel) flattenSecuritySslSshProfileHostExemptions(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceSecuritySslSshProfileHostExemptionsModel {
	if input == nil {
		return &datasourceSecuritySslSshProfileHostExemptionsModel{}
	}
	if m == nil {
		m = &datasourceSecuritySslSshProfileHostExemptionsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["primaryKey"]; ok {
		m.PrimaryKey = parseStringValue(v)
	}

	if v, ok := o["datasource"]; ok {
		m.Datasource = parseStringValue(v)
	}

	return m
}

func (s *datasourceSecuritySslSshProfileModel) flattenSecuritySslSshProfileHostExemptionsList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []datasourceSecuritySslSshProfileHostExemptionsModel {
	if o == nil {
		return []datasourceSecuritySslSshProfileHostExemptionsModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument host_exemptions is not type of []interface{}.", "")
		return []datasourceSecuritySslSshProfileHostExemptionsModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []datasourceSecuritySslSshProfileHostExemptionsModel{}
	}

	values := make([]datasourceSecuritySslSshProfileHostExemptionsModel, len(l))
	for i, ele := range l {
		var m datasourceSecuritySslSshProfileHostExemptionsModel
		if i < len(s.HostExemptions) {
			m = s.HostExemptions[i]
		}
		values[i] = *m.flattenSecuritySslSshProfileHostExemptions(ctx, ele, diags)
	}

	return values
}

func (m *datasourceSecuritySslSshProfileUrlCategoryExemptionsModel) flattenSecuritySslSshProfileUrlCategoryExemptions(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceSecuritySslSshProfileUrlCategoryExemptionsModel {
	if input == nil {
		return &datasourceSecuritySslSshProfileUrlCategoryExemptionsModel{}
	}
	if m == nil {
		m = &datasourceSecuritySslSshProfileUrlCategoryExemptionsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["primaryKey"]; ok {
		m.PrimaryKey = parseStringValue(v)
	}

	if v, ok := o["datasource"]; ok {
		m.Datasource = parseStringValue(v)
	}

	return m
}

func (s *datasourceSecuritySslSshProfileModel) flattenSecuritySslSshProfileUrlCategoryExemptionsList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []datasourceSecuritySslSshProfileUrlCategoryExemptionsModel {
	if o == nil {
		return []datasourceSecuritySslSshProfileUrlCategoryExemptionsModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument url_category_exemptions is not type of []interface{}.", "")
		return []datasourceSecuritySslSshProfileUrlCategoryExemptionsModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []datasourceSecuritySslSshProfileUrlCategoryExemptionsModel{}
	}

	values := make([]datasourceSecuritySslSshProfileUrlCategoryExemptionsModel, len(l))
	for i, ele := range l {
		var m datasourceSecuritySslSshProfileUrlCategoryExemptionsModel
		if i < len(s.UrlCategoryExemptions) {
			m = s.UrlCategoryExemptions[i]
		}
		values[i] = *m.flattenSecuritySslSshProfileUrlCategoryExemptions(ctx, ele, diags)
	}

	return values
}
