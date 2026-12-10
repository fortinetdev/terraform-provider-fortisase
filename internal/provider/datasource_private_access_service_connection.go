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
var _ datasource.DataSource = &datasourcePrivateAccessServiceConnection{}

func newDatasourcePrivateAccessServiceConnection() datasource.DataSource {
	return &datasourcePrivateAccessServiceConnection{}
}

type datasourcePrivateAccessServiceConnection struct {
	fortiClient  *FortiClient
	resourceName string
}

// datasourcePrivateAccessServiceConnectionModel describes the datasource data model.
type datasourcePrivateAccessServiceConnectionModel struct {
	Ftntid              types.String                                               `tfsdk:"ftntid"`
	Type                types.String                                               `tfsdk:"type"`
	ConfigState         types.String                                               `tfsdk:"config_state"`
	SeqNum              types.Float64                                              `tfsdk:"seq_num"`
	FailedMessage       types.String                                               `tfsdk:"failed_message"`
	Config              *datasourcePrivateAccessServiceConnectionConfigModel       `tfsdk:"config"`
	CommonConfig        *datasourcePrivateAccessServiceConnectionCommonConfigModel `tfsdk:"common_config"`
	IpAssigned          []datasourcePrivateAccessServiceConnectionIpAssignedModel  `tfsdk:"ip_assigned"`
	ServiceConnectionId types.String                                               `tfsdk:"service_connection_id"`
}

func (r *datasourcePrivateAccessServiceConnection) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_private_access_service_connection"
}

func (r *datasourcePrivateAccessServiceConnection) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Secure Private Access Resource API for FortiSASE.",
		Attributes: map[string]schema.Attribute{
			"ftntid": schema.StringAttribute{
				MarkdownDescription: "Unique ID of the service connection.",
				Computed:            true,
			},
			"type": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("overlay", "loopback"),
				},
				MarkdownDescription: "BGP routing design. Must match the network configuration.\nSupported values: overlay, loopback.",
				Computed:            true,
			},
			"config_state": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidatorwarning.OneOf("success", "failed", "creating", "updating", "deleting", "resetting"),
				},
				MarkdownDescription: "Configuration state of service connection. `resetting` while a reset is running.\nSupported values: success, failed, creating, updating, deleting, resetting.",
				Computed:            true,
			},
			"seq_num": schema.Float64Attribute{
				MarkdownDescription: "Sequence number of the service connection, unique per tenant.",
				Computed:            true,
			},
			"failed_message": schema.StringAttribute{
				MarkdownDescription: "Failure message from configuring the service connection.",
				Computed:            true,
			},
			"service_connection_id": schema.StringAttribute{
				MarkdownDescription: "The UUID of the service connection.",
				Required:            true,
			},
			"config": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"alias": schema.StringAttribute{
						MarkdownDescription: "Alias for the service connection.",
						Computed:            true,
					},
					"auth": schema.StringAttribute{
						Validators: []validator.String{
							stringvalidatorwarning.OneOf("pki", "psk"),
						},
						MarkdownDescription: "IPsec authentication method.\nSupported values: pki, psk.",
						Computed:            true,
					},
					"bgp_peer_ip": schema.StringAttribute{
						MarkdownDescription: "BGP peer IP.",
						Computed:            true,
					},
					"ipsec_cert_name": schema.StringAttribute{
						MarkdownDescription: "Name of the IPsec authentication certificate uploaded to FortiSASE.",
						Computed:            true,
					},
					"ipsec_ike_version": schema.StringAttribute{
						Validators: []validator.String{
							stringvalidatorwarning.OneOf("2"),
						},
						MarkdownDescription: "IKE version for IPsec.\nSupported values: 2.",
						Computed:            true,
					},
					"ipsec_peer_name": schema.StringAttribute{
						MarkdownDescription: "Name of the peer PKI user created on FortiSASE for IPsec authentication.",
						Computed:            true,
					},
					"ipsec_remote_gw": schema.StringAttribute{
						MarkdownDescription: "IPsec remote gateway IP.",
						Computed:            true,
					},
					"overlay_network_id": schema.StringAttribute{
						MarkdownDescription: "Integer ID of the overlay.",
						Computed:            true,
					},
					"route_map_tag": schema.StringAttribute{
						MarkdownDescription: "Route map tag.",
						Computed:            true,
					},
					"region_cost": schema.MapAttribute{
						MarkdownDescription: "Cost value that sets the priority of each FortiSASE spoke.",
						Computed:            true,
						ElementType:         types.Int64Type,
					},
					"backup_links": schema.ListNestedAttribute{
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									MarkdownDescription: "Unique ID of the additional IPsec overlay.",
									Computed:            true,
								},
								"alias": schema.StringAttribute{
									MarkdownDescription: "Alias for the additional overlay of the service connection.",
									Computed:            true,
								},
								"auth": schema.StringAttribute{
									Validators: []validator.String{
										stringvalidatorwarning.OneOf("pki", "psk"),
									},
									MarkdownDescription: "IPsec authentication method.\nSupported values: pki, psk.",
									Computed:            true,
								},
								"ipsec_cert_name": schema.StringAttribute{
									MarkdownDescription: "Name of the IPsec authentication certificate uploaded to FortiSASE.",
									Computed:            true,
								},
								"ipsec_ike_version": schema.StringAttribute{
									Validators: []validator.String{
										stringvalidatorwarning.OneOf("2"),
									},
									MarkdownDescription: "IKE version for IPsec.\nSupported values: 2.",
									Computed:            true,
								},
								"ipsec_peer_name": schema.StringAttribute{
									MarkdownDescription: "Name of the peer PKI user created on FortiSASE for IPsec authentication.",
									Computed:            true,
								},
								"ipsec_remote_gw": schema.StringAttribute{
									MarkdownDescription: "IPsec remote gateway IP.",
									Computed:            true,
								},
								"overlay_network_id": schema.StringAttribute{
									MarkdownDescription: "Integer ID of the overlay.",
									Computed:            true,
								},
							},
						},
						Computed: true,
					},
				},
				Computed: true,
			},
			"common_config": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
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
						MarkdownDescription: "Health check IP, used to measure jitter, latency, and packet loss.",
						Computed:            true,
					},
					"hub_solution": schema.StringAttribute{
						Validators: []validator.String{
							stringvalidatorwarning.OneOf("self", "managed"),
						},
						MarkdownDescription: "Who runs the hub. `self` is a hub of your own; `managed` is a hub\nFortiSASE runs for you.\n.\nSupported values: self, managed.",
						Computed:            true,
					},
					"remote_asn": schema.StringAttribute{
						MarkdownDescription: "Remote AS number expression for a managed hub.\n",
						Computed:            true,
					},
					"spac_bgp_router_ids_subnet": schema.StringAttribute{
						MarkdownDescription: "Router ID subnet of the managed hub, in CIDR notation.\n",
						Computed:            true,
					},
				},
				Computed: true,
			},
			"ip_assigned": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Unique ID of the BGP router ID assignment.",
							Computed:            true,
						},
						"sdwan_common_id": schema.StringAttribute{
							MarkdownDescription: "Unique ID of the related network configuration.",
							Computed:            true,
						},
						"bgp_router_id": schema.StringAttribute{
							MarkdownDescription: "BGP router ID assigned from the router ID subnet.",
							Computed:            true,
						},
						"site_id": schema.StringAttribute{
							MarkdownDescription: "ID of the FortiSASE spoke.",
							Computed:            true,
						},
						"region": schema.StringAttribute{
							MarkdownDescription: "Airport code of the FortiSASE spoke region.",
							Computed:            true,
						},
					},
				},
				Computed: true,
			},
		},
	}
}

func (r *datasourcePrivateAccessServiceConnection) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
	r.resourceName = "fortisase_private_access_service_connection"
}

func (r *datasourcePrivateAccessServiceConnection) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	diags := &resp.Diagnostics
	var data datasourcePrivateAccessServiceConnectionModel

	// Read Terraform prior config data into the model
	diags.Append(req.Config.Get(ctx, &data)...)

	if diags.HasError() {
		return
	}

	mkey := data.ServiceConnectionId.ValueString()

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey
	input_model.URLParams = *(data.getURLObjectPrivateAccessServiceConnection(ctx, "read", diags))

	read_output, err := c.ReadPrivateAccessServiceConnections(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to read data source %s: %v", r.resourceName, err),
			getErrorDetail(&input_model, read_output),
		)
		return
	}

	diags.Append(data.refreshPrivateAccessServiceConnection(ctx, read_output)...)
	if diags.HasError() {
		return
	}

	diags.Append(resp.State.Set(ctx, &data)...)
}

func (m *datasourcePrivateAccessServiceConnectionModel) refreshPrivateAccessServiceConnection(ctx context.Context, o map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	if o == nil {
		return diags
	}

	if v, ok := o["id"]; ok {
		m.Ftntid = parseStringValue(v)
	}

	if v, ok := o["type"]; ok {
		m.Type = parseStringValue(v)
	}

	if v, ok := o["config_state"]; ok {
		m.ConfigState = parseStringValue(v)
	}

	if v, ok := o["seq_num"]; ok {
		m.SeqNum = parseFloat64Value(v)
	}

	if v, ok := o["failed_message"]; ok {
		m.FailedMessage = parseStringValue(v)
	}

	if v, ok := o["config"]; ok {
		m.Config = m.Config.flattenPrivateAccessServiceConnectionConfig(ctx, v, &diags)
	}

	if v, ok := o["common_config"]; ok {
		m.CommonConfig = m.CommonConfig.flattenPrivateAccessServiceConnectionCommonConfig(ctx, v, &diags)
	}

	if v, ok := o["ip_assigned"]; ok {
		m.IpAssigned = m.flattenPrivateAccessServiceConnectionIpAssignedList(ctx, v, &diags)
	}

	return diags
}

func (data *datasourcePrivateAccessServiceConnectionModel) getURLObjectPrivateAccessServiceConnection(ctx context.Context, ope string, diags *diag.Diagnostics) *map[string]interface{} {
	result := make(map[string]interface{})
	if !data.ServiceConnectionId.IsNull() && !data.ServiceConnectionId.IsUnknown() {
		result["service-connection-id"] = data.ServiceConnectionId.ValueString()
	}

	return &result
}

type datasourcePrivateAccessServiceConnectionConfigModel struct {
	Alias            types.String                                                     `tfsdk:"alias"`
	Auth             types.String                                                     `tfsdk:"auth"`
	BgpPeerIp        types.String                                                     `tfsdk:"bgp_peer_ip"`
	IpsecCertName    types.String                                                     `tfsdk:"ipsec_cert_name"`
	IpsecIkeVersion  types.String                                                     `tfsdk:"ipsec_ike_version"`
	IpsecPeerName    types.String                                                     `tfsdk:"ipsec_peer_name"`
	IpsecRemoteGw    types.String                                                     `tfsdk:"ipsec_remote_gw"`
	OverlayNetworkId types.String                                                     `tfsdk:"overlay_network_id"`
	RouteMapTag      types.String                                                     `tfsdk:"route_map_tag"`
	RegionCost       types.Map                                                        `tfsdk:"region_cost"`
	BackupLinks      []datasourcePrivateAccessServiceConnectionConfigBackupLinksModel `tfsdk:"backup_links"`
}

type datasourcePrivateAccessServiceConnectionConfigBackupLinksModel struct {
	Id               types.String `tfsdk:"id"`
	Alias            types.String `tfsdk:"alias"`
	Auth             types.String `tfsdk:"auth"`
	IpsecCertName    types.String `tfsdk:"ipsec_cert_name"`
	IpsecIkeVersion  types.String `tfsdk:"ipsec_ike_version"`
	IpsecPeerName    types.String `tfsdk:"ipsec_peer_name"`
	IpsecRemoteGw    types.String `tfsdk:"ipsec_remote_gw"`
	OverlayNetworkId types.String `tfsdk:"overlay_network_id"`
}

type datasourcePrivateAccessServiceConnectionCommonConfigModel struct {
	ConfigState            types.String `tfsdk:"config_state"`
	BgpDesign              types.String `tfsdk:"bgp_design"`
	BgpRouterIdsSubnet     types.String `tfsdk:"bgp_router_ids_subnet"`
	AsNumber               types.String `tfsdk:"as_number"`
	RecursiveNextHop       types.Bool   `tfsdk:"recursive_next_hop"`
	SdwanRuleEnable        types.Bool   `tfsdk:"sdwan_rule_enable"`
	SdwanHealthCheckVm     types.String `tfsdk:"sdwan_health_check_vm"`
	HubSolution            types.String `tfsdk:"hub_solution"`
	RemoteAsn              types.String `tfsdk:"remote_asn"`
	SpacBgpRouterIdsSubnet types.String `tfsdk:"spac_bgp_router_ids_subnet"`
}

type datasourcePrivateAccessServiceConnectionIpAssignedModel struct {
	Id            types.String `tfsdk:"id"`
	SdwanCommonId types.String `tfsdk:"sdwan_common_id"`
	BgpRouterId   types.String `tfsdk:"bgp_router_id"`
	SiteId        types.String `tfsdk:"site_id"`
	Region        types.String `tfsdk:"region"`
}

func (m *datasourcePrivateAccessServiceConnectionConfigModel) flattenPrivateAccessServiceConnectionConfig(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourcePrivateAccessServiceConnectionConfigModel {
	if input == nil {
		return &datasourcePrivateAccessServiceConnectionConfigModel{}
	}
	if m == nil {
		m = &datasourcePrivateAccessServiceConnectionConfigModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["alias"]; ok {
		m.Alias = parseStringValue(v)
	}

	if v, ok := o["auth"]; ok {
		m.Auth = parseStringValue(v)
	}

	if v, ok := o["bgp_peer_ip"]; ok {
		m.BgpPeerIp = parseStringValue(v)
	}

	if v, ok := o["ipsec_cert_name"]; ok {
		m.IpsecCertName = parseStringValue(v)
	}

	if v, ok := o["ipsec_ike_version"]; ok {
		m.IpsecIkeVersion = parseStringValue(v)
	}

	if v, ok := o["ipsec_peer_name"]; ok {
		m.IpsecPeerName = parseStringValue(v)
	}

	if v, ok := o["ipsec_remote_gw"]; ok {
		m.IpsecRemoteGw = parseStringValue(v)
	}

	if v, ok := o["overlay_network_id"]; ok {
		m.OverlayNetworkId = parseStringValue(v)
	}

	if v, ok := o["route_map_tag"]; ok {
		m.RouteMapTag = parseStringValue(v)
	}

	if v, ok := o["region_cost"]; ok {
		m.RegionCost = parseMapValue(ctx, v, types.Int64Type)
	}

	if v, ok := o["backup_links"]; ok {
		m.BackupLinks = m.flattenPrivateAccessServiceConnectionConfigBackupLinksList(ctx, v, diags)
	}

	return m
}

func (m *datasourcePrivateAccessServiceConnectionConfigBackupLinksModel) flattenPrivateAccessServiceConnectionConfigBackupLinks(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourcePrivateAccessServiceConnectionConfigBackupLinksModel {
	if input == nil {
		return &datasourcePrivateAccessServiceConnectionConfigBackupLinksModel{}
	}
	if m == nil {
		m = &datasourcePrivateAccessServiceConnectionConfigBackupLinksModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["id"]; ok {
		m.Id = parseStringValue(v)
	}

	if v, ok := o["alias"]; ok {
		m.Alias = parseStringValue(v)
	}

	if v, ok := o["auth"]; ok {
		m.Auth = parseStringValue(v)
	}

	if v, ok := o["ipsec_cert_name"]; ok {
		m.IpsecCertName = parseStringValue(v)
	}

	if v, ok := o["ipsec_ike_version"]; ok {
		m.IpsecIkeVersion = parseStringValue(v)
	}

	if v, ok := o["ipsec_peer_name"]; ok {
		m.IpsecPeerName = parseStringValue(v)
	}

	if v, ok := o["ipsec_remote_gw"]; ok {
		m.IpsecRemoteGw = parseStringValue(v)
	}

	if v, ok := o["overlay_network_id"]; ok {
		m.OverlayNetworkId = parseStringValue(v)
	}

	return m
}

func (s *datasourcePrivateAccessServiceConnectionConfigModel) flattenPrivateAccessServiceConnectionConfigBackupLinksList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []datasourcePrivateAccessServiceConnectionConfigBackupLinksModel {
	if o == nil {
		return []datasourcePrivateAccessServiceConnectionConfigBackupLinksModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument backup_links is not type of []interface{}.", "")
		return []datasourcePrivateAccessServiceConnectionConfigBackupLinksModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []datasourcePrivateAccessServiceConnectionConfigBackupLinksModel{}
	}

	values := make([]datasourcePrivateAccessServiceConnectionConfigBackupLinksModel, len(l))
	for i, ele := range l {
		var m datasourcePrivateAccessServiceConnectionConfigBackupLinksModel
		if i < len(s.BackupLinks) {
			m = s.BackupLinks[i]
		}
		values[i] = *m.flattenPrivateAccessServiceConnectionConfigBackupLinks(ctx, ele, diags)
	}

	return values
}

func (m *datasourcePrivateAccessServiceConnectionCommonConfigModel) flattenPrivateAccessServiceConnectionCommonConfig(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourcePrivateAccessServiceConnectionCommonConfigModel {
	if input == nil {
		return &datasourcePrivateAccessServiceConnectionCommonConfigModel{}
	}
	if m == nil {
		m = &datasourcePrivateAccessServiceConnectionCommonConfigModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["config_state"]; ok {
		m.ConfigState = parseStringValue(v)
	}

	if v, ok := o["bgp_design"]; ok {
		m.BgpDesign = parseStringValue(v)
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

	return m
}

func (m *datasourcePrivateAccessServiceConnectionIpAssignedModel) flattenPrivateAccessServiceConnectionIpAssigned(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourcePrivateAccessServiceConnectionIpAssignedModel {
	if input == nil {
		return &datasourcePrivateAccessServiceConnectionIpAssignedModel{}
	}
	if m == nil {
		m = &datasourcePrivateAccessServiceConnectionIpAssignedModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["id"]; ok {
		m.Id = parseStringValue(v)
	}

	if v, ok := o["sdwan_common_id"]; ok {
		m.SdwanCommonId = parseStringValue(v)
	}

	if v, ok := o["bgp_router_id"]; ok {
		m.BgpRouterId = parseStringValue(v)
	}

	if v, ok := o["site_id"]; ok {
		m.SiteId = parseStringValue(v)
	}

	if v, ok := o["region"]; ok {
		m.Region = parseStringValue(v)
	}

	return m
}

func (s *datasourcePrivateAccessServiceConnectionModel) flattenPrivateAccessServiceConnectionIpAssignedList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []datasourcePrivateAccessServiceConnectionIpAssignedModel {
	if o == nil {
		return []datasourcePrivateAccessServiceConnectionIpAssignedModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument ip_assigned is not type of []interface{}.", "")
		return []datasourcePrivateAccessServiceConnectionIpAssignedModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []datasourcePrivateAccessServiceConnectionIpAssignedModel{}
	}

	values := make([]datasourcePrivateAccessServiceConnectionIpAssignedModel, len(l))
	for i, ele := range l {
		var m datasourcePrivateAccessServiceConnectionIpAssignedModel
		if i < len(s.IpAssigned) {
			m = s.IpAssigned[i]
		}
		values[i] = *m.flattenPrivateAccessServiceConnectionIpAssigned(ctx, ele, diags)
	}

	return values
}
