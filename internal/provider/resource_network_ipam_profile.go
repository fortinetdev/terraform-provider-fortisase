// Copyright 2020 Fortinet, Inc. All rights reserved.
package provider

import (
	"context"
	"fmt"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/sdkcore"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/validators/float64validatorwarning"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/validators/stringvalidatorwarning"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &resourceNetworkIpamProfile{}

func newResourceNetworkIpamProfile() resource.Resource {
	return &resourceNetworkIpamProfile{}
}

type resourceNetworkIpamProfile struct {
	fortiClient  *FortiClient
	resourceName string
}

// resourceNetworkIpamProfileModel describes the resource data model.
type resourceNetworkIpamProfileModel struct {
	ID                           types.String                           `tfsdk:"id"`
	PrimaryKey                   types.String                           `tfsdk:"primary_key"`
	Alias                        types.String                           `tfsdk:"alias"`
	Pools                        []resourceNetworkIpamProfilePoolsModel `tfsdk:"pools"`
	IpamExpandThreshold          types.Float64                          `tfsdk:"ipam_expand_threshold"`
	IpamExpandSubnetSize         types.Float64                          `tfsdk:"ipam_expand_subnet_size"`
	IpamShrinkIdleDays           types.Float64                          `tfsdk:"ipam_shrink_idle_days"`
	AllowedConcurrentIpsecClient types.Float64                          `tfsdk:"allowed_concurrent_ipsec_client"`
}

func (r *resourceNetworkIpamProfile) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network_ipam_profile"
}

func (r *resourceNetworkIpamProfile) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "IPAM Profiles Resource API V2 for FortiSASE.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Identifier, required by Terraform, not configurable.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"primary_key": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.LengthBetween(1, 68),
				},
				MarkdownDescription: "Stable identifier for the profile, and the name of the profile's FortiOS address group.\nLength between 1 and 68.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"alias": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.LengthAtMost(79),
				},
				MarkdownDescription: "Free-text display label. An empty string clears a previously set alias; omitting the field on a PUT leaves the stored value untouched.\nLength at most 79.",
				Computed:            true,
				Optional:            true,
			},
			"ipam_expand_threshold": schema.Float64Attribute{
				Validators: []validator.Float64{
					float64validatorwarning.Between(1, 65535),
				},
				MarkdownDescription: "Minimum number of unassigned addresses to maintain in the group. When available addresses fall below this value, a new subnet is added automatically.\nValue between 1 and 65535.",
				Computed:            true,
				Optional:            true,
			},
			"ipam_expand_subnet_size": schema.Float64Attribute{
				Validators: []validator.Float64{
					float64validatorwarning.Between(4, 16777216),
				},
				MarkdownDescription: "Number of addresses in each subnet added on expansion. Must be a power of 2 between 4 and 16777216. A newly created profile that omits this is created with 256 (a /24). Changing it does not resize an existing subnet. Every pool must hold at least this many addresses; a pool added on edit must also hold at least `$meta.addedPoolMinSize` addresses when the profile carries it, because an existing subnet may be that large.\nValue between 4 and 16777216.",
				Computed:            true,
				Optional:            true,
			},
			"ipam_shrink_idle_days": schema.Float64Attribute{
				Validators: []validator.Float64{
					float64validatorwarning.AtMost(65535),
				},
				MarkdownDescription: "Number of consecutive days a group must have excess capacity before an address is removed. Set to 0 to disable shrinking.\nValue at most 65535.",
				Computed:            true,
				Optional:            true,
			},
			"allowed_concurrent_ipsec_client": schema.Float64Attribute{
				Validators: []validator.Float64{
					float64validatorwarning.Between(256, 3840),
				},
				MarkdownDescription: "How many concurrent IPsec clients may be connected at once. Accepted only on the 'IPAM_Default' profile, and only while the tenant is undergoing VPN migration.\nValue between 256 and 3840.",
				Computed:            true,
				Optional:            true,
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
							Optional:            true,
						},
						"excluded_subnets": schema.ListNestedAttribute{
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"subnet": schema.StringAttribute{
										Validators: []validator.String{
											stringvalidatorwarning.LengthAtLeast(1),
										},
										Computed: true,
										Optional: true,
									},
								},
							},
							Computed: true,
							Optional: true,
						},
					},
				},
				Computed: true,
				Optional: true,
			},
		},
	}
}

func (r *resourceNetworkIpamProfile) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *resourceNetworkIpamProfile) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	lock := r.fortiClient.GetResourceLock("NetworkIpamProfile")
	lock.Lock()
	defer lock.Unlock()
	var data resourceNetworkIpamProfileModel
	diags := &resp.Diagnostics

	// Read Terraform config data into the model
	diags.Append(req.Config.Get(ctx, &data)...)
	if diags.HasError() {
		return
	}

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.BodyParams = *(data.getCreateObjectNetworkIpamProfile(ctx, diags))
	input_model.URLParams = *(data.getURLObjectNetworkIpamProfile(ctx, "create", diags))

	if diags.HasError() {
		return
	}
	mkey := data.PrimaryKey.ValueString()
	output, err := c.CreateNetworkIpamProfile(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to create resource %s: %v", r.resourceName, err),
			getErrorDetail(&input_model, output),
		)
		return
	}

	if responseMkey, ok := getCreateResponseMkey(output, "primaryKey"); ok {
		mkey = responseMkey
	}
	data.ID = types.StringValue(mkey)
	var read_input_model forticlient.InputModel
	read_input_model.Mkey = mkey
	read_input_model.URLParams = *(data.getURLObjectNetworkIpamProfile(ctx, "read", diags))

	read_output, err := c.ReadNetworkIpamProfile(&read_input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to read resource %s: %v", r.resourceName, err),
			getErrorDetail(&read_input_model, read_output),
		)
		return
	}

	diags.Append(data.refreshNetworkIpamProfile(ctx, read_output)...)
	if diags.HasError() {
		return
	}

	diags.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourceNetworkIpamProfile) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	lock := r.fortiClient.GetResourceLock("NetworkIpamProfile")
	lock.Lock()
	defer lock.Unlock()
	diags := &resp.Diagnostics

	// Read Terraform plan data into the model
	var state resourceNetworkIpamProfileModel
	diags.Append(req.State.Get(ctx, &state)...)
	if diags.HasError() {
		return
	}

	var data resourceNetworkIpamProfileModel
	diags.Append(req.Config.Get(ctx, &data)...)
	if diags.HasError() {
		return
	}
	data.ID = state.ID

	mkey := state.ID.ValueString()

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey
	input_model.BodyParams = *(data.getUpdateObjectNetworkIpamProfile(ctx, state, diags))
	input_model.URLParams = *(data.getURLObjectNetworkIpamProfile(ctx, "update", diags))

	if diags.HasError() {
		return
	}

	output, err := c.UpdateNetworkIpamProfile(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to update resource %s: %v", r.resourceName, err),
			getErrorDetail(&input_model, output),
		)
		return
	}
	var read_input_model forticlient.InputModel
	read_input_model.Mkey = mkey
	read_input_model.URLParams = *(data.getURLObjectNetworkIpamProfile(ctx, "read", diags))

	read_output, err := c.ReadNetworkIpamProfile(&read_input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to read resource %s: %v", r.resourceName, err),
			getErrorDetail(&read_input_model, read_output),
		)
		return
	}

	diags.Append(data.refreshNetworkIpamProfile(ctx, read_output)...)
	if diags.HasError() {
		return
	}

	diags.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourceNetworkIpamProfile) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	lock := r.fortiClient.GetResourceLock("NetworkIpamProfile")
	lock.Lock()
	defer lock.Unlock()
	diags := &resp.Diagnostics
	var data resourceNetworkIpamProfileModel

	// Read Terraform prior state data into the model
	diags.Append(req.State.Get(ctx, &data)...)

	if diags.HasError() {
		return
	}

	mkey := data.ID.ValueString()

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey
	input_model.URLParams = *(data.getURLObjectNetworkIpamProfile(ctx, "delete", diags))

	output, err := c.DeleteNetworkIpamProfile(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to delete resource %s: %v", r.resourceName, err),
			getErrorDetail(&input_model, output),
		)
		return
	}
}

func (r *resourceNetworkIpamProfile) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	diags := &resp.Diagnostics
	var data resourceNetworkIpamProfileModel

	// Read Terraform prior state data into the model
	diags.Append(req.State.Get(ctx, &data)...)

	if diags.HasError() {
		return
	}

	mkey := data.ID.ValueString()

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey
	input_model.URLParams = *(data.getURLObjectNetworkIpamProfile(ctx, "read", diags))

	read_output, err := c.ReadNetworkIpamProfile(&input_model)
	if err != nil {
		if isNotFoundResponse(read_output) {
			resp.State.RemoveResource(ctx)
			return
		}
		diags.AddError(
			fmt.Sprintf("Error to read resource %s: %v", r.resourceName, err),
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

func (r *resourceNetworkIpamProfile) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("primary_key"), req.ID)...)
}

func (m *resourceNetworkIpamProfileModel) refreshNetworkIpamProfile(ctx context.Context, o map[string]interface{}) diag.Diagnostics {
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

func (data *resourceNetworkIpamProfileModel) getCreateObjectNetworkIpamProfile(ctx context.Context, diags *diag.Diagnostics) *map[string]interface{} {
	result := make(map[string]interface{})
	if !data.PrimaryKey.IsNull() && !data.PrimaryKey.IsUnknown() {
		result["primaryKey"] = data.PrimaryKey.ValueString()
	}

	if !data.Alias.IsNull() && !data.Alias.IsUnknown() {
		result["alias"] = data.Alias.ValueString()
	}

	result["pools"] = data.expandNetworkIpamProfilePoolsList(ctx, data.Pools, diags)

	if !data.IpamExpandThreshold.IsNull() && !data.IpamExpandThreshold.IsUnknown() {
		result["ipamExpandThreshold"] = data.IpamExpandThreshold.ValueFloat64()
	}

	if !data.IpamExpandSubnetSize.IsNull() && !data.IpamExpandSubnetSize.IsUnknown() {
		result["ipamExpandSubnetSize"] = data.IpamExpandSubnetSize.ValueFloat64()
	}

	if !data.IpamShrinkIdleDays.IsNull() && !data.IpamShrinkIdleDays.IsUnknown() {
		result["ipamShrinkIdleDays"] = data.IpamShrinkIdleDays.ValueFloat64()
	}

	if !data.AllowedConcurrentIpsecClient.IsNull() && !data.AllowedConcurrentIpsecClient.IsUnknown() {
		result["allowedConcurrentIpsecClient"] = data.AllowedConcurrentIpsecClient.ValueFloat64()
	}

	return &result
}

func (data *resourceNetworkIpamProfileModel) getUpdateObjectNetworkIpamProfile(ctx context.Context, state resourceNetworkIpamProfileModel, diags *diag.Diagnostics) *map[string]interface{} {
	result := make(map[string]interface{})
	if !data.PrimaryKey.IsNull() && !data.PrimaryKey.IsUnknown() {
		result["primaryKey"] = data.PrimaryKey.ValueString()
	}

	if !data.Alias.IsNull() && !data.Alias.IsUnknown() {
		result["alias"] = data.Alias.ValueString()
	}

	if data.Pools != nil {
		result["pools"] = data.expandNetworkIpamProfilePoolsList(ctx, data.Pools, diags)
	}

	if !data.IpamExpandThreshold.IsNull() && !data.IpamExpandThreshold.IsUnknown() {
		result["ipamExpandThreshold"] = data.IpamExpandThreshold.ValueFloat64()
	}

	if !data.IpamExpandSubnetSize.IsNull() && !data.IpamExpandSubnetSize.IsUnknown() {
		result["ipamExpandSubnetSize"] = data.IpamExpandSubnetSize.ValueFloat64()
	}

	if !data.IpamShrinkIdleDays.IsNull() && !data.IpamShrinkIdleDays.IsUnknown() {
		result["ipamShrinkIdleDays"] = data.IpamShrinkIdleDays.ValueFloat64()
	}

	if !data.AllowedConcurrentIpsecClient.IsNull() && !data.AllowedConcurrentIpsecClient.IsUnknown() {
		result["allowedConcurrentIpsecClient"] = data.AllowedConcurrentIpsecClient.ValueFloat64()
	}

	return &result
}

func (data *resourceNetworkIpamProfileModel) getURLObjectNetworkIpamProfile(ctx context.Context, ope string, diags *diag.Diagnostics) *map[string]interface{} {
	result := make(map[string]interface{})
	if !data.PrimaryKey.IsNull() && !data.PrimaryKey.IsUnknown() {
		result["primaryKey"] = data.PrimaryKey.ValueString()
	}

	return &result
}

type resourceNetworkIpamProfilePoolsModel struct {
	Subnet          types.String                                          `tfsdk:"subnet"`
	ExcludedSubnets []resourceNetworkIpamProfilePoolsExcludedSubnetsModel `tfsdk:"excluded_subnets"`
}

type resourceNetworkIpamProfilePoolsExcludedSubnetsModel struct {
	Subnet types.String `tfsdk:"subnet"`
}

func (m *resourceNetworkIpamProfilePoolsModel) flattenNetworkIpamProfilePools(ctx context.Context, input interface{}, diags *diag.Diagnostics) *resourceNetworkIpamProfilePoolsModel {
	if input == nil {
		return &resourceNetworkIpamProfilePoolsModel{}
	}
	if m == nil {
		m = &resourceNetworkIpamProfilePoolsModel{}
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

func (s *resourceNetworkIpamProfileModel) flattenNetworkIpamProfilePoolsList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []resourceNetworkIpamProfilePoolsModel {
	if o == nil {
		return []resourceNetworkIpamProfilePoolsModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument pools is not type of []interface{}.", "")
		return []resourceNetworkIpamProfilePoolsModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []resourceNetworkIpamProfilePoolsModel{}
	}

	values := make([]resourceNetworkIpamProfilePoolsModel, len(l))
	for i, ele := range l {
		var m resourceNetworkIpamProfilePoolsModel
		if i < len(s.Pools) {
			m = s.Pools[i]
		}
		values[i] = *m.flattenNetworkIpamProfilePools(ctx, ele, diags)
	}

	return values
}

func (m *resourceNetworkIpamProfilePoolsExcludedSubnetsModel) flattenNetworkIpamProfilePoolsExcludedSubnets(ctx context.Context, input interface{}, diags *diag.Diagnostics) *resourceNetworkIpamProfilePoolsExcludedSubnetsModel {
	if input == nil {
		return &resourceNetworkIpamProfilePoolsExcludedSubnetsModel{}
	}
	if m == nil {
		m = &resourceNetworkIpamProfilePoolsExcludedSubnetsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["subnet"]; ok {
		m.Subnet = parseStringValue(v)
	}

	return m
}

func (s *resourceNetworkIpamProfilePoolsModel) flattenNetworkIpamProfilePoolsExcludedSubnetsList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []resourceNetworkIpamProfilePoolsExcludedSubnetsModel {
	if o == nil {
		return []resourceNetworkIpamProfilePoolsExcludedSubnetsModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument excluded_subnets is not type of []interface{}.", "")
		return []resourceNetworkIpamProfilePoolsExcludedSubnetsModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []resourceNetworkIpamProfilePoolsExcludedSubnetsModel{}
	}

	values := make([]resourceNetworkIpamProfilePoolsExcludedSubnetsModel, len(l))
	for i, ele := range l {
		var m resourceNetworkIpamProfilePoolsExcludedSubnetsModel
		if i < len(s.ExcludedSubnets) {
			m = s.ExcludedSubnets[i]
		}
		values[i] = *m.flattenNetworkIpamProfilePoolsExcludedSubnets(ctx, ele, diags)
	}

	return values
}

func (data *resourceNetworkIpamProfilePoolsModel) expandNetworkIpamProfilePools(ctx context.Context, diags *diag.Diagnostics) map[string]interface{} {
	result := make(map[string]interface{})
	if !data.Subnet.IsNull() && !data.Subnet.IsUnknown() {
		result["subnet"] = data.Subnet.ValueString()
	}

	result["excludedSubnets"] = data.expandNetworkIpamProfilePoolsExcludedSubnetsList(ctx, data.ExcludedSubnets, diags)

	return result
}

func (s *resourceNetworkIpamProfileModel) expandNetworkIpamProfilePoolsList(ctx context.Context, l []resourceNetworkIpamProfilePoolsModel, diags *diag.Diagnostics) []map[string]interface{} {
	result := make([]map[string]interface{}, len(l))
	for i, item := range l {
		result[i] = item.expandNetworkIpamProfilePools(ctx, diags)
	}
	return result
}

func (data *resourceNetworkIpamProfilePoolsExcludedSubnetsModel) expandNetworkIpamProfilePoolsExcludedSubnets(ctx context.Context, diags *diag.Diagnostics) map[string]interface{} {
	result := make(map[string]interface{})
	if !data.Subnet.IsNull() && !data.Subnet.IsUnknown() {
		result["subnet"] = data.Subnet.ValueString()
	}

	return result
}

func (s *resourceNetworkIpamProfilePoolsModel) expandNetworkIpamProfilePoolsExcludedSubnetsList(ctx context.Context, l []resourceNetworkIpamProfilePoolsExcludedSubnetsModel, diags *diag.Diagnostics) []map[string]interface{} {
	result := make([]map[string]interface{}, len(l))
	for i, item := range l {
		result[i] = item.expandNetworkIpamProfilePoolsExcludedSubnets(ctx, diags)
	}
	return result
}
