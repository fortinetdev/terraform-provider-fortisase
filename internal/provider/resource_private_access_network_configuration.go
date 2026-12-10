// Copyright 2020 Fortinet, Inc. All rights reserved.
package provider

import (
	"context"
	"fmt"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/sdkcore"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/validators/stringvalidatorwarning"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"time"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &resourcePrivateAccessNetworkConfiguration{}

func newResourcePrivateAccessNetworkConfiguration() resource.Resource {
	return &resourcePrivateAccessNetworkConfiguration{}
}

type resourcePrivateAccessNetworkConfiguration struct {
	fortiClient  *FortiClient
	resourceName string
}

// resourcePrivateAccessNetworkConfigurationModel describes the resource data model.
type resourcePrivateAccessNetworkConfigurationModel struct {
	ID                     types.String `tfsdk:"id"`
	BgpRouterIdsSubnet     types.String `tfsdk:"bgp_router_ids_subnet"`
	AsNumber               types.String `tfsdk:"as_number"`
	RecursiveNextHop       types.Bool   `tfsdk:"recursive_next_hop"`
	SdwanRuleEnable        types.Bool   `tfsdk:"sdwan_rule_enable"`
	SdwanHealthCheckVm     types.String `tfsdk:"sdwan_health_check_vm"`
	HubSolution            types.String `tfsdk:"hub_solution"`
	RemoteAsn              types.String `tfsdk:"remote_asn"`
	SpacBgpRouterIdsSubnet types.String `tfsdk:"spac_bgp_router_ids_subnet"`
	MultiAs                types.Bool   `tfsdk:"multi_as"`
	ConfigState            types.String `tfsdk:"config_state"`
	BgpDesign              types.String `tfsdk:"bgp_design"`
}

func (r *resourcePrivateAccessNetworkConfiguration) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_private_access_network_configuration"
}

func (r *resourcePrivateAccessNetworkConfiguration) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Secure Private Access Resource API for FortiSASE.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Identifier, required by Terraform, not configurable.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"bgp_router_ids_subnet": schema.StringAttribute{
				MarkdownDescription: "Unused subnet from which FortiSASE assigns the loopback interface IP addresses used as BGP router IDs on its security PoPs. The minimum size is /28.",
				Computed:            true,
				Optional:            true,
			},
			"as_number": schema.StringAttribute{
				MarkdownDescription: "Autonomous System Number (ASN).",
				Computed:            true,
				Optional:            true,
			},
			"recursive_next_hop": schema.BoolAttribute{
				MarkdownDescription: "BGP recursive routing. Enabling this setting allows inter-hub connectivity. It must be enabled when `bgp_design` is loopback.",
				Computed:            true,
				Optional:            true,
			},
			"sdwan_rule_enable": schema.BoolAttribute{
				MarkdownDescription: "Hub selection method. When enabled, the highest-priority service connection that meets the minimum SLA requirements is selected. Otherwise, BGP MED (Multi-Exit Discriminator) is used.",
				Computed:            true,
				Optional:            true,
			},
			"sdwan_health_check_vm": schema.StringAttribute{
				MarkdownDescription: "Health check IP, used to measure jitter, latency, and packet loss. Required when `hub_solution` is `self`; a `managed` hub instead requires `remote_asn` and `spac_bgp_router_ids_subnet`.",
				Computed:            true,
				Optional:            true,
			},
			"hub_solution": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("self", "managed"),
				},
				MarkdownDescription: "Who runs the hub. `self` is a hub of your own; `managed` is a hub\nFortiSASE runs for you. A managed hub needs the managed hub option\nenabled on the tenant.\n.\nSupported values: self, managed.",
				Computed:            true,
				Optional:            true,
			},
			"remote_asn": schema.StringAttribute{
				MarkdownDescription: "Remote AS number expression for a managed hub. Required at create\nwhen `hub_solution` is `managed`.\n",
				Computed:            true,
				Optional:            true,
			},
			"spac_bgp_router_ids_subnet": schema.StringAttribute{
				MarkdownDescription: "Router ID subnet of the managed hub, in CIDR notation. Cannot be\nchanged after creation: a different value returns 400. Ignored on a\n`self` hub.\n",
				Computed:            true,
				Optional:            true,
			},
			"multi_as": schema.BoolAttribute{
				MarkdownDescription: "Multi-AS. On a managed hub the value is fixed by FortiSASE.",
				Optional:            true,
			},
			"config_state": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("success", "failed", "creating", "updating", "deleting"),
				},
				MarkdownDescription: "Configuration state of the network configuration.\nSupported values: success, failed, creating, updating, deleting.",
				Computed:            true,
			},
			"bgp_design": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("overlay", "loopback"),
				},
				MarkdownDescription: "BGP routing design.\nSupported values: overlay, loopback.",
				Computed:            true,
				Optional:            true,
			},
		},
	}
}

func (r *resourcePrivateAccessNetworkConfiguration) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
	r.resourceName = "fortisase_private_access_network_configuration"
}

func (r *resourcePrivateAccessNetworkConfiguration) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data resourcePrivateAccessNetworkConfigurationModel
	diags := &resp.Diagnostics

	// Read Terraform config data into the model
	diags.Append(req.Config.Get(ctx, &data)...)
	if diags.HasError() {
		return
	}

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.BodyParams = *(data.getCreateObjectPrivateAccessNetworkConfiguration(ctx, diags))

	if diags.HasError() {
		return
	}
	output, err := c.CreatePrivateAccessNetworkConfiguration(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to create resource %s: %v", r.resourceName, err),
			getErrorDetail(&input_model, output),
		)
		return
	}

	mkey := "PrivateAccessNetworkConfiguration"
	data.ID = types.StringValue(mkey)
	var read_input_model forticlient.InputModel
	read_input_model.Mkey = mkey

	read_output := make(map[string]interface{})
	for i := 0; i < 20; i++ {
		time.Sleep(10 * time.Second)
		read_output, err = c.ReadPrivateAccessNetworkConfiguration(&read_input_model)
		if err != nil {
			diags.AddError(
				fmt.Sprintf("Error to read resource %s: %v", r.resourceName, err),
				getErrorDetail(&read_input_model, read_output),
			)
			return
		}
		if v, ok := read_output["config_state"]; ok {
			if v != "success" {
				continue
			}
		}
		break
	}

	diags.Append(data.refreshPrivateAccessNetworkConfiguration(ctx, read_output)...)
	if diags.HasError() {
		return
	}

	diags.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourcePrivateAccessNetworkConfiguration) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	diags := &resp.Diagnostics

	// Read Terraform plan data into the model
	var state resourcePrivateAccessNetworkConfigurationModel
	diags.Append(req.State.Get(ctx, &state)...)
	if diags.HasError() {
		return
	}

	var data resourcePrivateAccessNetworkConfigurationModel
	diags.Append(req.Config.Get(ctx, &data)...)
	if diags.HasError() {
		return
	}
	data.ID = state.ID

	mkey := state.ID.ValueString()

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey
	input_model.BodyParams = *(data.getUpdateObjectPrivateAccessNetworkConfiguration(ctx, state, diags))

	if diags.HasError() {
		return
	}

	output, err := c.UpdatePrivateAccessNetworkConfiguration(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to update resource %s: %v", r.resourceName, err),
			getErrorDetail(&input_model, output),
		)
		return
	}
	var read_input_model forticlient.InputModel
	read_input_model.Mkey = mkey

	read_output := make(map[string]interface{})
	for i := 0; i < 20; i++ {
		time.Sleep(10 * time.Second)
		read_output, err = c.ReadPrivateAccessNetworkConfiguration(&read_input_model)
		if err != nil {
			diags.AddError(
				fmt.Sprintf("Error to read resource %s: %v", r.resourceName, err),
				getErrorDetail(&read_input_model, read_output),
			)
			return
		}
		if v, ok := read_output["config_state"]; ok {
			if v != "success" {
				continue
			}
		}
		break
	}

	diags.Append(data.refreshPrivateAccessNetworkConfiguration(ctx, read_output)...)
	if diags.HasError() {
		return
	}

	diags.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourcePrivateAccessNetworkConfiguration) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	diags := &resp.Diagnostics
	var data resourcePrivateAccessNetworkConfigurationModel

	// Read Terraform prior state data into the model
	diags.Append(req.State.Get(ctx, &data)...)

	if diags.HasError() {
		return
	}

	mkey := data.ID.ValueString()

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey

	output, err := c.DeletePrivateAccessNetworkConfiguration(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to delete resource %s: %v", r.resourceName, err),
			getErrorDetail(&input_model, output),
		)
		return
	}
	read_output := make(map[string]interface{})
	for i := 0; i < 20; i++ {
		time.Sleep(10 * time.Second)
		read_output, err = c.ReadPrivateAccessNetworkConfiguration(&input_model)
		if err != nil || len(read_output) == 0 {
			// Delete success
			return
		}
	}
	diags.AddError(
		fmt.Sprintf("Error to delete resource %s: %v", r.resourceName, err),
		fmt.Sprintf("The resource still exists %s: %v", r.resourceName, read_output),
	)
}

func (r *resourcePrivateAccessNetworkConfiguration) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	diags := &resp.Diagnostics
	var data resourcePrivateAccessNetworkConfigurationModel

	// Read Terraform prior state data into the model
	diags.Append(req.State.Get(ctx, &data)...)

	if diags.HasError() {
		return
	}

	mkey := data.ID.ValueString()

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey

	read_output, err := c.ReadPrivateAccessNetworkConfiguration(&input_model)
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

	diags.Append(data.refreshPrivateAccessNetworkConfiguration(ctx, read_output)...)
	if diags.HasError() {
		return
	}

	diags.Append(resp.State.Set(ctx, &data)...)
}

func (r *resourcePrivateAccessNetworkConfiguration) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m *resourcePrivateAccessNetworkConfigurationModel) refreshPrivateAccessNetworkConfiguration(ctx context.Context, o map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	if o == nil {
		return diags
	}

	if v, ok := o["bgp_router_ids_subnet"]; ok {
		m.BgpRouterIdsSubnet = parseStringValue(v)
	}

	if v, ok := o["as_number"]; ok {
		m.AsNumber = parseStringValue(v)
	}

	if v, ok := o["recursive_next_hop"]; ok {
		m.RecursiveNextHop = parseBoolValue(v)
	}

	if v, ok := o["sdwan_rule_enable"]; ok {
		m.SdwanRuleEnable = parseBoolValue(v)
	}

	if v, ok := o["sdwan_health_check_vm"]; ok {
		m.SdwanHealthCheckVm = parseStringValue(v)
	}

	if v, ok := o["hub_solution"]; ok {
		m.HubSolution = parseStringValue(v)
	}

	if v, ok := o["remote_asn"]; ok {
		m.RemoteAsn = parseStringValue(v)
	}

	if v, ok := o["spac_bgp_router_ids_subnet"]; ok {
		m.SpacBgpRouterIdsSubnet = parseStringValue(v)
	}

	if v, ok := o["config_state"]; ok {
		m.ConfigState = parseStringValue(v)
	}

	if v, ok := o["bgp_design"]; ok {
		m.BgpDesign = parseStringValue(v)
	}

	return diags
}

func (data *resourcePrivateAccessNetworkConfigurationModel) getCreateObjectPrivateAccessNetworkConfiguration(ctx context.Context, diags *diag.Diagnostics) *map[string]interface{} {
	result := make(map[string]interface{})
	if !data.BgpRouterIdsSubnet.IsNull() && !data.BgpRouterIdsSubnet.IsUnknown() {
		result["bgp_router_ids_subnet"] = data.BgpRouterIdsSubnet.ValueString()
	}

	if !data.AsNumber.IsNull() && !data.AsNumber.IsUnknown() {
		result["as_number"] = data.AsNumber.ValueString()
	}

	if !data.RecursiveNextHop.IsNull() && !data.RecursiveNextHop.IsUnknown() {
		result["recursive_next_hop"] = data.RecursiveNextHop.ValueBool()
	}

	if !data.SdwanRuleEnable.IsNull() && !data.SdwanRuleEnable.IsUnknown() {
		result["sdwan_rule_enable"] = data.SdwanRuleEnable.ValueBool()
	}

	if !data.SdwanHealthCheckVm.IsNull() && !data.SdwanHealthCheckVm.IsUnknown() {
		result["sdwan_health_check_vm"] = data.SdwanHealthCheckVm.ValueString()
	}

	if !data.HubSolution.IsNull() && !data.HubSolution.IsUnknown() {
		result["hub_solution"] = data.HubSolution.ValueString()
	}

	if !data.RemoteAsn.IsNull() && !data.RemoteAsn.IsUnknown() {
		result["remote_asn"] = data.RemoteAsn.ValueString()
	}

	if !data.SpacBgpRouterIdsSubnet.IsNull() && !data.SpacBgpRouterIdsSubnet.IsUnknown() {
		result["spac_bgp_router_ids_subnet"] = data.SpacBgpRouterIdsSubnet.ValueString()
	}

	if !data.MultiAs.IsNull() && !data.MultiAs.IsUnknown() {
		result["multi_as"] = data.MultiAs.ValueBool()
	}

	if !data.BgpDesign.IsNull() && !data.BgpDesign.IsUnknown() {
		result["bgp_design"] = data.BgpDesign.ValueString()
	}

	return &result
}

func (data *resourcePrivateAccessNetworkConfigurationModel) getUpdateObjectPrivateAccessNetworkConfiguration(ctx context.Context, state resourcePrivateAccessNetworkConfigurationModel, diags *diag.Diagnostics) *map[string]interface{} {
	result := make(map[string]interface{})
	if !data.BgpRouterIdsSubnet.IsNull() && !data.BgpRouterIdsSubnet.IsUnknown() {
		result["bgp_router_ids_subnet"] = data.BgpRouterIdsSubnet.ValueString()
	}

	if !data.AsNumber.IsNull() && !data.AsNumber.IsUnknown() {
		result["as_number"] = data.AsNumber.ValueString()
	}

	if !data.RecursiveNextHop.IsNull() && !data.RecursiveNextHop.IsUnknown() {
		result["recursive_next_hop"] = data.RecursiveNextHop.ValueBool()
	}

	if !data.SdwanRuleEnable.IsNull() && !data.SdwanRuleEnable.IsUnknown() {
		result["sdwan_rule_enable"] = data.SdwanRuleEnable.ValueBool()
	}

	if !data.SdwanHealthCheckVm.IsNull() && !data.SdwanHealthCheckVm.IsUnknown() {
		result["sdwan_health_check_vm"] = data.SdwanHealthCheckVm.ValueString()
	}

	if !data.HubSolution.IsNull() && !data.HubSolution.IsUnknown() {
		result["hub_solution"] = data.HubSolution.ValueString()
	}

	if !data.RemoteAsn.IsNull() && !data.RemoteAsn.IsUnknown() {
		result["remote_asn"] = data.RemoteAsn.ValueString()
	}

	if !data.SpacBgpRouterIdsSubnet.IsNull() && !data.SpacBgpRouterIdsSubnet.IsUnknown() {
		result["spac_bgp_router_ids_subnet"] = data.SpacBgpRouterIdsSubnet.ValueString()
	}

	if !data.MultiAs.IsNull() && !data.MultiAs.IsUnknown() {
		result["multi_as"] = data.MultiAs.ValueBool()
	}

	return &result
}
