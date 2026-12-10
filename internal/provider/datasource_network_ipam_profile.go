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
var _ datasource.DataSource = &datasourceNetworkIpamProfile{}

func newDatasourceNetworkIpamProfile() datasource.DataSource {
	return &datasourceNetworkIpamProfile{}
}

type datasourceNetworkIpamProfile struct {
	fortiClient  *FortiClient
	resourceName string
}

// datasourceNetworkIpamProfileModel describes the datasource data model.
type datasourceNetworkIpamProfileModel struct {
	PrimaryKey                   types.String                             `tfsdk:"primary_key"`
	Alias                        types.String                             `tfsdk:"alias"`
	Pools                        []datasourceNetworkIpamProfilePoolsModel `tfsdk:"pools"`
	IpamExpandThreshold          types.Float64                            `tfsdk:"ipam_expand_threshold"`
	IpamExpandSubnetSize         types.Float64                            `tfsdk:"ipam_expand_subnet_size"`
	IpamShrinkIdleDays           types.Float64                            `tfsdk:"ipam_shrink_idle_days"`
	AllowedConcurrentIpsecClient types.Float64                            `tfsdk:"allowed_concurrent_ipsec_client"`
}

func (r *datasourceNetworkIpamProfile) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network_ipam_profile"
}

func (r *datasourceNetworkIpamProfile) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "IPAM Profiles Resource API V2 for FortiSASE.",
		Attributes: map[string]schema.Attribute{
			"primary_key": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.LengthBetween(1, 68),
				},
				MarkdownDescription: "Stable identifier for the profile, and the name of the profile's FortiOS address group.\nLength between 1 and 68.",
				Required:            true,
			},
			"alias": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.LengthAtMost(79),
				},
				MarkdownDescription: "Free-text display label. An empty string clears a previously set alias; omitting the field on a PUT leaves the stored value untouched.\nLength at most 79.",
				Computed:            true,
			},
			"ipam_expand_threshold": schema.Float64Attribute{
				Validators: []validator.Float64{
					float64validatorwarning.Between(1, 65535),
				},
				MarkdownDescription: "Minimum number of unassigned addresses to maintain in the group. When available addresses fall below this value, a new subnet is added automatically.\nValue between 1 and 65535.",
				Computed:            true,
			},
			"ipam_expand_subnet_size": schema.Float64Attribute{
				Validators: []validator.Float64{
					float64validatorwarning.Between(4, 16777216),
				},
				MarkdownDescription: "Number of addresses in each subnet added on expansion. Must be a power of 2 between 4 and 16777216. A newly created profile that omits this is created with 256 (a /24). Changing it does not resize an existing subnet. Every pool must hold at least this many addresses; a pool added on edit must also hold at least `$meta.addedPoolMinSize` addresses when the profile carries it, because an existing subnet may be that large.\nValue between 4 and 16777216.",
				Computed:            true,
			},
			"ipam_shrink_idle_days": schema.Float64Attribute{
				Validators: []validator.Float64{
					float64validatorwarning.AtMost(65535),
				},
				MarkdownDescription: "Number of consecutive days a group must have excess capacity before an address is removed. Set to 0 to disable shrinking.\nValue at most 65535.",
				Computed:            true,
			},
			"allowed_concurrent_ipsec_client": schema.Float64Attribute{
				Validators: []validator.Float64{
					float64validatorwarning.Between(256, 3840),
				},
				MarkdownDescription: "How many concurrent IPsec clients may be connected at once. Accepted only on the 'IPAM_Default' profile, and only while the tenant is undergoing VPN migration.\nValue between 256 and 3840.",
				Computed:            true,
			},
			"pools": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"subnet": schema.StringAttribute{
							Validators: []validator.String{
								stringvalidatorwarning.LengthAtLeast(1),
							},
							MarkdownDescription: "Identifies the pool: a subnet matching one the tenant already has edits that pool, a new subnet creates one, and an omitted subnet deletes it. The FortiOS pool name is server-owned and derived from this.\nLength at least 1.",
							Computed:            true,
						},
						"excluded_subnets": schema.ListNestedAttribute{
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"subnet": schema.StringAttribute{
										Validators: []validator.String{
											stringvalidatorwarning.LengthAtLeast(1),
										},
										Computed: true,
									},
								},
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

func (r *datasourceNetworkIpamProfile) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
	r.resourceName = "fortisase_network_ipam_profile"
}

func (r *datasourceNetworkIpamProfile) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	diags := &resp.Diagnostics
	var data datasourceNetworkIpamProfileModel

	// Read Terraform prior config data into the model
	diags.Append(req.Config.Get(ctx, &data)...)

	if diags.HasError() {
		return
	}

	mkey := data.PrimaryKey.ValueString()

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey
	input_model.URLParams = *(data.getURLObjectNetworkIpamProfile(ctx, "read", diags))

	read_output, err := c.ReadNetworkIpamProfile(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to read data source %s: %v", r.resourceName, err),
			getErrorDetail(&input_model, read_output),
		)
		return
	}

	diags.Append(data.refreshNetworkIpamProfile(ctx, read_output)...)
	if diags.HasError() {
		return
	}

	diags.Append(resp.State.Set(ctx, &data)...)
}

func (m *datasourceNetworkIpamProfileModel) refreshNetworkIpamProfile(ctx context.Context, o map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	if o == nil {
		return diags
	}

	if v, ok := o["alias"]; ok {
		m.Alias = parseStringValue(v)
	}

	if v, ok := o["pools"]; ok {
		m.Pools = m.flattenNetworkIpamProfilePoolsList(ctx, v, &diags)
	}

	if v, ok := o["ipamExpandThreshold"]; ok {
		m.IpamExpandThreshold = parseFloat64Value(v)
	}

	if v, ok := o["ipamExpandSubnetSize"]; ok {
		m.IpamExpandSubnetSize = parseFloat64Value(v)
	}

	if v, ok := o["ipamShrinkIdleDays"]; ok {
		m.IpamShrinkIdleDays = parseFloat64Value(v)
	}

	if v, ok := o["allowedConcurrentIpsecClient"]; ok {
		m.AllowedConcurrentIpsecClient = parseFloat64Value(v)
	}

	return diags
}

func (data *datasourceNetworkIpamProfileModel) getURLObjectNetworkIpamProfile(ctx context.Context, ope string, diags *diag.Diagnostics) *map[string]interface{} {
	result := make(map[string]interface{})
	if !data.PrimaryKey.IsNull() && !data.PrimaryKey.IsUnknown() {
		result["primaryKey"] = data.PrimaryKey.ValueString()
	}

	return &result
}

type datasourceNetworkIpamProfilePoolsModel struct {
	Subnet          types.String                                            `tfsdk:"subnet"`
	ExcludedSubnets []datasourceNetworkIpamProfilePoolsExcludedSubnetsModel `tfsdk:"excluded_subnets"`
}

type datasourceNetworkIpamProfilePoolsExcludedSubnetsModel struct {
	Subnet types.String `tfsdk:"subnet"`
}

func (m *datasourceNetworkIpamProfilePoolsModel) flattenNetworkIpamProfilePools(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceNetworkIpamProfilePoolsModel {
	if input == nil {
		return &datasourceNetworkIpamProfilePoolsModel{}
	}
	if m == nil {
		m = &datasourceNetworkIpamProfilePoolsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["subnet"]; ok {
		m.Subnet = parseStringValue(v)
	}

	if v, ok := o["excludedSubnets"]; ok {
		m.ExcludedSubnets = m.flattenNetworkIpamProfilePoolsExcludedSubnetsList(ctx, v, diags)
	}

	return m
}

func (s *datasourceNetworkIpamProfileModel) flattenNetworkIpamProfilePoolsList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []datasourceNetworkIpamProfilePoolsModel {
	if o == nil {
		return []datasourceNetworkIpamProfilePoolsModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument pools is not type of []interface{}.", "")
		return []datasourceNetworkIpamProfilePoolsModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []datasourceNetworkIpamProfilePoolsModel{}
	}

	values := make([]datasourceNetworkIpamProfilePoolsModel, len(l))
	for i, ele := range l {
		var m datasourceNetworkIpamProfilePoolsModel
		if i < len(s.Pools) {
			m = s.Pools[i]
		}
		values[i] = *m.flattenNetworkIpamProfilePools(ctx, ele, diags)
	}

	return values
}

func (m *datasourceNetworkIpamProfilePoolsExcludedSubnetsModel) flattenNetworkIpamProfilePoolsExcludedSubnets(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceNetworkIpamProfilePoolsExcludedSubnetsModel {
	if input == nil {
		return &datasourceNetworkIpamProfilePoolsExcludedSubnetsModel{}
	}
	if m == nil {
		m = &datasourceNetworkIpamProfilePoolsExcludedSubnetsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["subnet"]; ok {
		m.Subnet = parseStringValue(v)
	}

	return m
}

func (s *datasourceNetworkIpamProfilePoolsModel) flattenNetworkIpamProfilePoolsExcludedSubnetsList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []datasourceNetworkIpamProfilePoolsExcludedSubnetsModel {
	if o == nil {
		return []datasourceNetworkIpamProfilePoolsExcludedSubnetsModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument excluded_subnets is not type of []interface{}.", "")
		return []datasourceNetworkIpamProfilePoolsExcludedSubnetsModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []datasourceNetworkIpamProfilePoolsExcludedSubnetsModel{}
	}

	values := make([]datasourceNetworkIpamProfilePoolsExcludedSubnetsModel, len(l))
	for i, ele := range l {
		var m datasourceNetworkIpamProfilePoolsExcludedSubnetsModel
		if i < len(s.ExcludedSubnets) {
			m = s.ExcludedSubnets[i]
		}
		values[i] = *m.flattenNetworkIpamProfilePoolsExcludedSubnets(ctx, ele, diags)
	}

	return values
}
