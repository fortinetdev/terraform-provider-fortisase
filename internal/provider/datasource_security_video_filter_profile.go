// Copyright 2020 Fortinet, Inc. All rights reserved.
package provider

import (
	"context"
	"fmt"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/sdkcore"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/validators/stringvalidatorwarning"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &datasourceSecurityVideoFilterProfile{}

func newDatasourceSecurityVideoFilterProfile() datasource.DataSource {
	return &datasourceSecurityVideoFilterProfile{}
}

type datasourceSecurityVideoFilterProfile struct {
	fortiClient  *FortiClient
	resourceName string
}

// datasourceSecurityVideoFilterProfileModel describes the datasource data model.
type datasourceSecurityVideoFilterProfileModel struct {
	PrimaryKey        types.String                                                 `tfsdk:"primary_key"`
	FortiguardFilters []datasourceSecurityVideoFilterProfileFortiguardFiltersModel `tfsdk:"fortiguard_filters"`
	DefaultAction     types.String                                                 `tfsdk:"default_action"`
	Channels          []datasourceSecurityVideoFilterProfileChannelsModel          `tfsdk:"channels"`
	Direction         types.String                                                 `tfsdk:"direction"`
}

func (r *datasourceSecurityVideoFilterProfile) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_security_video_filter_profile"
}

func (r *datasourceSecurityVideoFilterProfile) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Video Filter Profile Resource API V2 for FortiSASE.",
		Attributes: map[string]schema.Attribute{
			"primary_key": schema.StringAttribute{
				Required: true,
			},
			"default_action": schema.StringAttribute{
				Computed: true,
			},
			"direction": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("internal", "internal-profiles", "outbound", "outbound-profiles"),
				},
				MarkdownDescription: "The direction of the target resource. `internal` and `outbound` are aliases of `internal-profiles` and `outbound-profiles`, matching the values returned in `$meta.direction`.\nSupported values: internal, internal-profiles, outbound, outbound-profiles.",
				Optional:            true,
			},
			"fortiguard_filters": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"action": schema.StringAttribute{
							Validators: []validator.String{
								stringvalidatorwarning.OneOf("allow", "monitor", "block", "default"),
							},
							Computed: true,
						},
						"category": schema.SingleNestedAttribute{
							Attributes: map[string]schema.Attribute{
								"primary_key": schema.StringAttribute{
									Computed: true,
								},
								"datasource": schema.StringAttribute{
									Validators: []validator.String{
										stringvalidatorwarning.OneOf("security/video-filter-fortiguard-categories"),
									},
									Computed: true,
								},
							},
							Computed: true,
						},
					},
				},
				Computed: true,
			},
			"channels": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"action": schema.StringAttribute{
							Validators: []validator.String{
								stringvalidatorwarning.OneOf("allow", "monitor", "block"),
							},
							Computed: true,
						},
						"name": schema.StringAttribute{
							Validators: []validator.String{
								stringvalidatorwarning.LengthBetween(1, 32),
							},
							Computed: true,
						},
						"channel_id": schema.StringAttribute{
							Validators: []validator.String{
								stringvalidatorwarning.LengthBetween(1, 64),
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

func (r *datasourceSecurityVideoFilterProfile) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
	r.resourceName = "fortisase_security_video_filter_profile"
}

func (r *datasourceSecurityVideoFilterProfile) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	diags := &resp.Diagnostics
	var data datasourceSecurityVideoFilterProfileModel

	// Read Terraform prior config data into the model
	diags.Append(req.Config.Get(ctx, &data)...)

	if diags.HasError() {
		return
	}

	mkey := data.PrimaryKey.ValueString()

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey
	input_model.URLParams = *(data.getURLObjectSecurityVideoFilterProfile(ctx, "read", diags))

	read_output, err := c.ReadSecurityVideoFilterProfile(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to read data source %s: %v", r.resourceName, err),
			getErrorDetail(&input_model, read_output),
		)
		return
	}

	diags.Append(data.refreshSecurityVideoFilterProfile(ctx, read_output)...)
	if diags.HasError() {
		return
	}

	diags.Append(resp.State.Set(ctx, &data)...)
}

func (m *datasourceSecurityVideoFilterProfileModel) refreshSecurityVideoFilterProfile(ctx context.Context, o map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	if o == nil {
		return diags
	}

	if v, ok := o["fortiguardFilters"]; ok {
		m.FortiguardFilters = m.flattenSecurityVideoFilterProfileFortiguardFiltersList(ctx, v, &diags)
	}

	if v, ok := o["defaultAction"]; ok {
		m.DefaultAction = parseStringValue(v)
	}

	if v, ok := o["channels"]; ok {
		m.Channels = m.flattenSecurityVideoFilterProfileChannelsList(ctx, v, &diags)
	}

	return diags
}

func (data *datasourceSecurityVideoFilterProfileModel) getURLObjectSecurityVideoFilterProfile(ctx context.Context, ope string, diags *diag.Diagnostics) *map[string]interface{} {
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

type datasourceSecurityVideoFilterProfileFortiguardFiltersModel struct {
	Action   types.String                                                        `tfsdk:"action"`
	Category *datasourceSecurityVideoFilterProfileFortiguardFiltersCategoryModel `tfsdk:"category"`
}

type datasourceSecurityVideoFilterProfileFortiguardFiltersCategoryModel struct {
	PrimaryKey types.String `tfsdk:"primary_key"`
	Datasource types.String `tfsdk:"datasource"`
}

type datasourceSecurityVideoFilterProfileChannelsModel struct {
	Action    types.String `tfsdk:"action"`
	Name      types.String `tfsdk:"name"`
	ChannelId types.String `tfsdk:"channel_id"`
}

func (m *datasourceSecurityVideoFilterProfileFortiguardFiltersModel) flattenSecurityVideoFilterProfileFortiguardFilters(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceSecurityVideoFilterProfileFortiguardFiltersModel {
	if input == nil {
		return &datasourceSecurityVideoFilterProfileFortiguardFiltersModel{}
	}
	if m == nil {
		m = &datasourceSecurityVideoFilterProfileFortiguardFiltersModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["action"]; ok {
		m.Action = parseStringValue(v)
	}

	if v, ok := o["category"]; ok {
		m.Category = m.Category.flattenSecurityVideoFilterProfileFortiguardFiltersCategory(ctx, v, diags)
	}

	return m
}

func (s *datasourceSecurityVideoFilterProfileModel) flattenSecurityVideoFilterProfileFortiguardFiltersList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []datasourceSecurityVideoFilterProfileFortiguardFiltersModel {
	if o == nil {
		return []datasourceSecurityVideoFilterProfileFortiguardFiltersModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument fortiguard_filters is not type of []interface{}.", "")
		return []datasourceSecurityVideoFilterProfileFortiguardFiltersModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []datasourceSecurityVideoFilterProfileFortiguardFiltersModel{}
	}

	values := make([]datasourceSecurityVideoFilterProfileFortiguardFiltersModel, len(l))
	for i, ele := range l {
		var m datasourceSecurityVideoFilterProfileFortiguardFiltersModel
		if i < len(s.FortiguardFilters) {
			m = s.FortiguardFilters[i]
		}
		values[i] = *m.flattenSecurityVideoFilterProfileFortiguardFilters(ctx, ele, diags)
	}

	return values
}

func (m *datasourceSecurityVideoFilterProfileFortiguardFiltersCategoryModel) flattenSecurityVideoFilterProfileFortiguardFiltersCategory(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceSecurityVideoFilterProfileFortiguardFiltersCategoryModel {
	if input == nil {
		return &datasourceSecurityVideoFilterProfileFortiguardFiltersCategoryModel{}
	}
	if m == nil {
		m = &datasourceSecurityVideoFilterProfileFortiguardFiltersCategoryModel{}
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

func (m *datasourceSecurityVideoFilterProfileChannelsModel) flattenSecurityVideoFilterProfileChannels(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceSecurityVideoFilterProfileChannelsModel {
	if input == nil {
		return &datasourceSecurityVideoFilterProfileChannelsModel{}
	}
	if m == nil {
		m = &datasourceSecurityVideoFilterProfileChannelsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["action"]; ok {
		m.Action = parseStringValue(v)
	}

	if v, ok := o["name"]; ok {
		m.Name = parseStringValue(v)
	}

	if v, ok := o["channelId"]; ok {
		m.ChannelId = parseStringValue(v)
	}

	return m
}

func (s *datasourceSecurityVideoFilterProfileModel) flattenSecurityVideoFilterProfileChannelsList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []datasourceSecurityVideoFilterProfileChannelsModel {
	if o == nil {
		return []datasourceSecurityVideoFilterProfileChannelsModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument channels is not type of []interface{}.", "")
		return []datasourceSecurityVideoFilterProfileChannelsModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []datasourceSecurityVideoFilterProfileChannelsModel{}
	}

	values := make([]datasourceSecurityVideoFilterProfileChannelsModel, len(l))
	for i, ele := range l {
		var m datasourceSecurityVideoFilterProfileChannelsModel
		if i < len(s.Channels) {
			m = s.Channels[i]
		}
		values[i] = *m.flattenSecurityVideoFilterProfileChannels(ctx, ele, diags)
	}

	return values
}
