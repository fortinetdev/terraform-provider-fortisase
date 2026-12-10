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
var _ datasource.DataSource = &datasourcePrivateAccessNetworkConfiguration{}

func newDatasourcePrivateAccessNetworkConfiguration() datasource.DataSource {
	return &datasourcePrivateAccessNetworkConfiguration{}
}

type datasourcePrivateAccessNetworkConfiguration struct {
	fortiClient  *FortiClient
	resourceName string
}

// datasourcePrivateAccessNetworkConfigurationModel describes the datasource data model.
type datasourcePrivateAccessNetworkConfigurationModel struct {
	BgpRouterIdsSubnet     types.String `tfsdk:"bgp_router_ids_subnet"`
	AsNumber               types.String `tfsdk:"as_number"`
	RecursiveNextHop       types.Bool   `tfsdk:"recursive_next_hop"`
	SdwanRuleEnable        types.Bool   `tfsdk:"sdwan_rule_enable"`
	SdwanHealthCheckVm     types.String `tfsdk:"sdwan_health_check_vm"`
	HubSolution            types.String `tfsdk:"hub_solution"`
	RemoteAsn              types.String `tfsdk:"remote_asn"`
	SpacBgpRouterIdsSubnet types.String `tfsdk:"spac_bgp_router_ids_subnet"`
	ConfigState            types.String `tfsdk:"config_state"`
	BgpDesign              types.String `tfsdk:"bgp_design"`
}

func (r *datasourcePrivateAccessNetworkConfiguration) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_private_access_network_configuration"
}

func (r *datasourcePrivateAccessNetworkConfiguration) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Secure Private Access Resource API for FortiSASE.",
		Attributes: map[string]schema.Attribute{
			"bgp_router_ids_subnet": schema.StringAttribute{
				MarkdownDescription: "Unused subnet from which FortiSASE assigns the loopback interface IP addresses used as BGP router IDs on its security PoPs. The minimum size is /28.",
				Computed:            true,
			},
			"as_number": schema.StringAttribute{
				MarkdownDescription: "Autonomous System Number (ASN).",
				Computed:            true,
			},
			"recursive_next_hop": schema.BoolAttribute{
				MarkdownDescription: "BGP recursive routing. Enabling this setting allows inter-hub connectivity. It must be enabled when `bgp_design` is loopback.",
				Computed:            true,
			},
			"sdwan_rule_enable": schema.BoolAttribute{
				MarkdownDescription: "Hub selection method. When enabled, the highest-priority service connection that meets the minimum SLA requirements is selected. Otherwise, BGP MED (Multi-Exit Discriminator) is used.",
				Computed:            true,
			},
			"sdwan_health_check_vm": schema.StringAttribute{
				MarkdownDescription: "Health check IP, used to measure jitter, latency, and packet loss. Required when `hub_solution` is `self`; a `managed` hub instead requires `remote_asn` and `spac_bgp_router_ids_subnet`.",
				Computed:            true,
			},
			"hub_solution": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("self", "managed"),
				},
				MarkdownDescription: "Who runs the hub. `self` is a hub of your own; `managed` is a hub\nFortiSASE runs for you. A managed hub needs the managed hub option\nenabled on the tenant.\n.\nSupported values: self, managed.",
				Computed:            true,
			},
			"remote_asn": schema.StringAttribute{
				MarkdownDescription: "Remote AS number expression for a managed hub. Required at create\nwhen `hub_solution` is `managed`.\n",
				Computed:            true,
			},
			"spac_bgp_router_ids_subnet": schema.StringAttribute{
				MarkdownDescription: "Router ID subnet of the managed hub, in CIDR notation. Cannot be\nchanged after creation: a different value returns 400. Ignored on a\n`self` hub.\n",
				Computed:            true,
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
			},
		},
	}
}

func (r *datasourcePrivateAccessNetworkConfiguration) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (r *datasourcePrivateAccessNetworkConfiguration) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	diags := &resp.Diagnostics
	var data datasourcePrivateAccessNetworkConfigurationModel

	// Read Terraform prior config data into the model
	diags.Append(req.Config.Get(ctx, &data)...)

	if diags.HasError() {
		return
	}

	var mkey interface{}

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey

	read_output, err := c.ReadPrivateAccessNetworkConfiguration(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to read data source %s: %v", r.resourceName, err),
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

func (m *datasourcePrivateAccessNetworkConfigurationModel) refreshPrivateAccessNetworkConfiguration(ctx context.Context, o map[string]interface{}) diag.Diagnostics {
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
