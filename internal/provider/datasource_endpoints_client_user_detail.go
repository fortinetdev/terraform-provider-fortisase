// Copyright 2020 Fortinet, Inc. All rights reserved.
package provider

import (
	"context"
	"fmt"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/sdkcore"
	"github.com/fortinetdev/terraform-provider-fortisase/internal/sdk/validators/float64validatorwarning"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &datasourceEndpointsClientUserDetail{}

func newDatasourceEndpointsClientUserDetail() datasource.DataSource {
	return &datasourceEndpointsClientUserDetail{}
}

type datasourceEndpointsClientUserDetail struct {
	fortiClient  *FortiClient
	resourceName string
}

// datasourceEndpointsClientUserDetailModel describes the datasource data model.
type datasourceEndpointsClientUserDetailModel struct {
	DeviceId                      types.Float64                                                        `tfsdk:"device_id"`
	Host                          types.String                                                         `tfsdk:"host"`
	Alias                         types.String                                                         `tfsdk:"alias"`
	Owner                         types.String                                                         `tfsdk:"owner"`
	Name                          types.String                                                         `tfsdk:"name"`
	IpAddr                        types.String                                                         `tfsdk:"ip_addr"`
	PublicIpAddr                  types.String                                                         `tfsdk:"public_ip_addr"`
	MacAddr                       types.String                                                         `tfsdk:"mac_addr"`
	OsVersion                     types.String                                                         `tfsdk:"os_version"`
	OsServicePack                 types.String                                                         `tfsdk:"os_service_pack"`
	DistinguishedName             types.String                                                         `tfsdk:"distinguished_name"`
	GroupTag                      types.String                                                         `tfsdk:"group_tag"`
	Sn                            types.String                                                         `tfsdk:"sn"`
	Model                         types.String                                                         `tfsdk:"model"`
	Vendor                        types.String                                                         `tfsdk:"vendor"`
	Cpu                           types.String                                                         `tfsdk:"cpu"`
	Memory                        types.String                                                         `tfsdk:"memory"`
	Hdd                           types.Float64                                                        `tfsdk:"hdd"`
	GroupId                       types.Float64                                                        `tfsdk:"group_id"`
	GroupName                     types.String                                                         `tfsdk:"group_name"`
	OrigGroupName                 types.String                                                         `tfsdk:"orig_group_name"`
	OrigGroupId                   types.Float64                                                        `tfsdk:"orig_group_id"`
	DomainId                      types.Float64                                                        `tfsdk:"domain_id"`
	InstallerName                 types.String                                                         `tfsdk:"installer_name"`
	DeploymentState               types.Float64                                                        `tfsdk:"deployment_state"`
	ScheduledInstallTime          types.String                                                         `tfsdk:"scheduled_install_time"`
	InstallationState             types.Float64                                                        `tfsdk:"installation_state"`
	DeploymentStateTime           types.String                                                         `tfsdk:"deployment_state_time"`
	DeploymentStateData           types.String                                                         `tfsdk:"deployment_state_data"`
	ForticlientId                 types.Float64                                                        `tfsdk:"forticlient_id"`
	Uid                           types.String                                                         `tfsdk:"uid"`
	Caps                          types.Float64                                                        `tfsdk:"caps"`
	FctSn                         types.String                                                         `tfsdk:"fct_sn"`
	FgtSn                         types.String                                                         `tfsdk:"fgt_sn"`
	LastSeen                      types.Float64                                                        `tfsdk:"last_seen"`
	Deregister                    types.Float64                                                        `tfsdk:"deregister"`
	RunCmd                        types.Float64                                                        `tfsdk:"run_cmd"`
	QuarantineMessage             types.String                                                         `tfsdk:"quarantine_message"`
	IsInstalled                   types.Bool                                                           `tfsdk:"is_installed"`
	IsManaged                     types.Bool                                                           `tfsdk:"is_managed"`
	IsMigrating                   types.Bool                                                           `tfsdk:"is_migrating"`
	IsEmsRegistered               types.Bool                                                           `tfsdk:"is_ems_registered"`
	IsEmsOnline                   types.Bool                                                           `tfsdk:"is_ems_online"`
	IsEmsOnnet                    types.Bool                                                           `tfsdk:"is_ems_onnet"`
	IsExcluded                    types.Float64                                                        `tfsdk:"is_excluded"`
	IsQuarantined                 types.Float64                                                        `tfsdk:"is_quarantined"`
	QuarantineAccessCode          types.String                                                         `tfsdk:"quarantine_access_code"`
	FctVersion                    types.String                                                         `tfsdk:"fct_version"`
	ComparableFctVersion          types.Float64                                                        `tfsdk:"comparable_fct_version"`
	UserDomain                    types.String                                                         `tfsdk:"user_domain"`
	Service                       types.String                                                         `tfsdk:"service"`
	ProfileName                   types.String                                                         `tfsdk:"profile_name"`
	IpListName                    types.String                                                         `tfsdk:"ip_list_name"`
	EndpointPolicyName            types.String                                                         `tfsdk:"endpoint_policy_name"`
	EndpointPolicyId              types.Float64                                                        `tfsdk:"endpoint_policy_id"`
	IsIpListSynced                types.Bool                                                           `tfsdk:"is_ip_list_synced"`
	ZtnaEnabled                   types.Bool                                                           `tfsdk:"ztna_enabled"`
	ZtnaSerial                    types.String                                                         `tfsdk:"ztna_serial"`
	AvInstalled                   types.Bool                                                           `tfsdk:"av_installed"`
	AvEnabled                     types.Bool                                                           `tfsdk:"av_enabled"`
	AvHidden                      types.Bool                                                           `tfsdk:"av_hidden"`
	RtpInstalled                  types.Bool                                                           `tfsdk:"rtp_installed"`
	RtpEnabled                    types.Bool                                                           `tfsdk:"rtp_enabled"`
	RtpHidden                     types.Bool                                                           `tfsdk:"rtp_hidden"`
	AeInstalled                   types.Bool                                                           `tfsdk:"ae_installed"`
	AeEnabled                     types.Bool                                                           `tfsdk:"ae_enabled"`
	AeHidden                      types.Bool                                                           `tfsdk:"ae_hidden"`
	CsInstalled                   types.Bool                                                           `tfsdk:"cs_installed"`
	CsEnabled                     types.Bool                                                           `tfsdk:"cs_enabled"`
	CsHidden                      types.Bool                                                           `tfsdk:"cs_hidden"`
	RmInstalled                   types.Bool                                                           `tfsdk:"rm_installed"`
	RmEnabled                     types.Bool                                                           `tfsdk:"rm_enabled"`
	RmHidden                      types.Bool                                                           `tfsdk:"rm_hidden"`
	FwInstalled                   types.Bool                                                           `tfsdk:"fw_installed"`
	FwEnabled                     types.Bool                                                           `tfsdk:"fw_enabled"`
	FwHidden                      types.Bool                                                           `tfsdk:"fw_hidden"`
	WfInstalled                   types.Bool                                                           `tfsdk:"wf_installed"`
	WfEnabled                     types.Bool                                                           `tfsdk:"wf_enabled"`
	WfHidden                      types.Bool                                                           `tfsdk:"wf_hidden"`
	VpnInstalled                  types.Bool                                                           `tfsdk:"vpn_installed"`
	VpnEnabled                    types.Bool                                                           `tfsdk:"vpn_enabled"`
	VpnHidden                     types.Bool                                                           `tfsdk:"vpn_hidden"`
	VulnInstalled                 types.Bool                                                           `tfsdk:"vuln_installed"`
	VulnEnabled                   types.Bool                                                           `tfsdk:"vuln_enabled"`
	VulnHidden                    types.Bool                                                           `tfsdk:"vuln_hidden"`
	SsomaInstalled                types.Bool                                                           `tfsdk:"ssoma_installed"`
	SsomaEnabled                  types.Bool                                                           `tfsdk:"ssoma_enabled"`
	SsomaHidden                   types.Bool                                                           `tfsdk:"ssoma_hidden"`
	SbInstalled                   types.Bool                                                           `tfsdk:"sb_installed"`
	SbEnabled                     types.Bool                                                           `tfsdk:"sb_enabled"`
	SbHidden                      types.Bool                                                           `tfsdk:"sb_hidden"`
	SbCloudInstalled              types.Bool                                                           `tfsdk:"sb_cloud_installed"`
	SbCloudEnabled                types.Bool                                                           `tfsdk:"sb_cloud_enabled"`
	SbCloudHidden                 types.Bool                                                           `tfsdk:"sb_cloud_hidden"`
	RsInstalled                   types.Bool                                                           `tfsdk:"rs_installed"`
	RsEnabled                     types.Bool                                                           `tfsdk:"rs_enabled"`
	RsHidden                      types.Bool                                                           `tfsdk:"rs_hidden"`
	AvSigVersion                  types.String                                                         `tfsdk:"av_sig_version"`
	AvEngVersion                  types.String                                                         `tfsdk:"av_eng_version"`
	VulnSigVersion                types.String                                                         `tfsdk:"vuln_sig_version"`
	VulnEngVersion                types.String                                                         `tfsdk:"vuln_eng_version"`
	AppSigVersion                 types.String                                                         `tfsdk:"app_sig_version"`
	AppEngVersion                 types.String                                                         `tfsdk:"app_eng_version"`
	RsSigVersion                  types.String                                                         `tfsdk:"rs_sig_version"`
	RsEngVersion                  types.String                                                         `tfsdk:"rs_eng_version"`
	AvLastScanType                types.Float64                                                        `tfsdk:"av_last_scan_type"`
	AvLastScanDate                types.String                                                         `tfsdk:"av_last_scan_date"`
	AvLastFullScanDate            types.String                                                         `tfsdk:"av_last_full_scan_date"`
	AvLastCancelledScanType       types.Float64                                                        `tfsdk:"av_last_cancelled_scan_type"`
	AvLastCancelledScanDate       types.String                                                         `tfsdk:"av_last_cancelled_scan_date"`
	AvScanScheduled               types.Bool                                                           `tfsdk:"av_scan_scheduled"`
	AvNextSchType                 types.Float64                                                        `tfsdk:"av_next_sch_type"`
	AvNextScanOn                  types.Float64                                                        `tfsdk:"av_next_scan_on"`
	AvNextScanHour                types.Float64                                                        `tfsdk:"av_next_scan_hour"`
	AvNextScanMin                 types.Float64                                                        `tfsdk:"av_next_scan_min"`
	AvNextScanType                types.Float64                                                        `tfsdk:"av_next_scan_type"`
	IsAvScanning                  types.Bool                                                           `tfsdk:"is_av_scanning"`
	LastVulnScan                  types.Float64                                                        `tfsdk:"last_vuln_scan"`
	VulnScanStatus                types.String                                                         `tfsdk:"vuln_scan_status"`
	VulnNextScheduled             types.Bool                                                           `tfsdk:"vuln_next_scheduled"`
	VulnNextSchType               types.Float64                                                        `tfsdk:"vuln_next_sch_type"`
	VulnNextScanOn                types.Float64                                                        `tfsdk:"vuln_next_scan_on"`
	VulnNextStartHour             types.Float64                                                        `tfsdk:"vuln_next_start_hour"`
	VulnNextStartMin              types.Float64                                                        `tfsdk:"vuln_next_start_min"`
	IsVulnScanning                types.Bool                                                           `tfsdk:"is_vuln_scanning"`
	AvEventsCount                 types.Float64                                                        `tfsdk:"av_events_count"`
	SbEventsCount                 types.Float64                                                        `tfsdk:"sb_events_count"`
	FwEventsCount                 types.Float64                                                        `tfsdk:"fw_events_count"`
	WfEventsCount                 types.Float64                                                        `tfsdk:"wf_events_count"`
	VulnEventsCount               types.Float64                                                        `tfsdk:"vuln_events_count"`
	SysEventsCount                types.Float64                                                        `tfsdk:"sys_events_count"`
	VulnEventsMaxSeverity         types.Float64                                                        `tfsdk:"vuln_events_max_severity"`
	ClassificationImportanceTagId types.Float64                                                        `tfsdk:"classification_importance_tag_id"`
	ClassificationTags            []datasourceEndpointsClientUserDetailClassificationTagsModel         `tfsdk:"classification_tags"`
	ComplianceVerificationTags    []datasourceEndpointsClientUserDetailComplianceVerificationTagsModel `tfsdk:"compliance_verification_tags"`
	ConnDetails                   []datasourceEndpointsClientUserDetailConnDetailsModel                `tfsdk:"conn_details"`
	HardwareDetails               *datasourceEndpointsClientUserDetailHardwareDetailsModel             `tfsdk:"hardware_details"`
	Forensics                     *datasourceEndpointsClientUserDetailForensicsModel                   `tfsdk:"forensics"`
	ForensicsEnabled              types.Bool                                                           `tfsdk:"forensics_enabled"`
	ClientUserId                  types.Float64                                                        `tfsdk:"client_user_id"`
}

func (r *datasourceEndpointsClientUserDetail) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_endpoints_client_user_detail"
}

func (r *datasourceEndpointsClientUserDetail) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Endpoint management monitor API for FortiSASE.",
		Attributes: map[string]schema.Attribute{
			"device_id": schema.Float64Attribute{
				Computed: true,
			},
			"host": schema.StringAttribute{
				Computed: true,
			},
			"alias": schema.StringAttribute{
				Computed: true,
			},
			"owner": schema.StringAttribute{
				Computed: true,
			},
			"name": schema.StringAttribute{
				Computed: true,
			},
			"ip_addr": schema.StringAttribute{
				Computed: true,
			},
			"public_ip_addr": schema.StringAttribute{
				Computed: true,
			},
			"mac_addr": schema.StringAttribute{
				Computed: true,
			},
			"os_version": schema.StringAttribute{
				Computed: true,
			},
			"os_service_pack": schema.StringAttribute{
				Computed: true,
			},
			"distinguished_name": schema.StringAttribute{
				Computed: true,
			},
			"group_tag": schema.StringAttribute{
				Computed: true,
			},
			"sn": schema.StringAttribute{
				Computed: true,
			},
			"model": schema.StringAttribute{
				Computed: true,
			},
			"vendor": schema.StringAttribute{
				Computed: true,
			},
			"cpu": schema.StringAttribute{
				Computed: true,
			},
			"memory": schema.StringAttribute{
				Computed: true,
			},
			"hdd": schema.Float64Attribute{
				Computed: true,
			},
			"group_id": schema.Float64Attribute{
				Computed: true,
			},
			"group_name": schema.StringAttribute{
				Computed: true,
			},
			"orig_group_name": schema.StringAttribute{
				Computed: true,
			},
			"orig_group_id": schema.Float64Attribute{
				Computed: true,
			},
			"domain_id": schema.Float64Attribute{
				Computed: true,
			},
			"installer_name": schema.StringAttribute{
				Computed: true,
			},
			"deployment_state": schema.Float64Attribute{
				Computed: true,
			},
			"scheduled_install_time": schema.StringAttribute{
				Computed: true,
			},
			"installation_state": schema.Float64Attribute{
				Computed: true,
			},
			"deployment_state_time": schema.StringAttribute{
				Computed: true,
			},
			"deployment_state_data": schema.StringAttribute{
				Computed: true,
			},
			"forticlient_id": schema.Float64Attribute{
				Computed: true,
			},
			"uid": schema.StringAttribute{
				Computed: true,
			},
			"caps": schema.Float64Attribute{
				Computed: true,
			},
			"fct_sn": schema.StringAttribute{
				Computed: true,
			},
			"fgt_sn": schema.StringAttribute{
				Computed: true,
			},
			"last_seen": schema.Float64Attribute{
				Computed: true,
			},
			"deregister": schema.Float64Attribute{
				Computed: true,
			},
			"run_cmd": schema.Float64Attribute{
				Computed: true,
			},
			"quarantine_message": schema.StringAttribute{
				Computed: true,
			},
			"is_installed": schema.BoolAttribute{
				Computed: true,
			},
			"is_managed": schema.BoolAttribute{
				Computed: true,
			},
			"is_migrating": schema.BoolAttribute{
				Computed: true,
			},
			"is_ems_registered": schema.BoolAttribute{
				Computed: true,
			},
			"is_ems_online": schema.BoolAttribute{
				Computed: true,
			},
			"is_ems_onnet": schema.BoolAttribute{
				Computed: true,
			},
			"is_excluded": schema.Float64Attribute{
				Computed: true,
			},
			"is_quarantined": schema.Float64Attribute{
				Computed: true,
			},
			"quarantine_access_code": schema.StringAttribute{
				Computed: true,
			},
			"fct_version": schema.StringAttribute{
				Computed: true,
			},
			"comparable_fct_version": schema.Float64Attribute{
				Computed: true,
			},
			"user_domain": schema.StringAttribute{
				Computed: true,
			},
			"service": schema.StringAttribute{
				Computed: true,
			},
			"profile_name": schema.StringAttribute{
				Computed: true,
			},
			"ip_list_name": schema.StringAttribute{
				Computed: true,
			},
			"endpoint_policy_name": schema.StringAttribute{
				Computed: true,
			},
			"endpoint_policy_id": schema.Float64Attribute{
				Computed: true,
			},
			"is_ip_list_synced": schema.BoolAttribute{
				Computed: true,
			},
			"ztna_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"ztna_serial": schema.StringAttribute{
				Computed: true,
			},
			"av_installed": schema.BoolAttribute{
				Computed: true,
			},
			"av_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"av_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"rtp_installed": schema.BoolAttribute{
				Computed: true,
			},
			"rtp_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"rtp_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"ae_installed": schema.BoolAttribute{
				Computed: true,
			},
			"ae_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"ae_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"cs_installed": schema.BoolAttribute{
				Computed: true,
			},
			"cs_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"cs_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"rm_installed": schema.BoolAttribute{
				Computed: true,
			},
			"rm_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"rm_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"fw_installed": schema.BoolAttribute{
				Computed: true,
			},
			"fw_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"fw_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"wf_installed": schema.BoolAttribute{
				Computed: true,
			},
			"wf_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"wf_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"vpn_installed": schema.BoolAttribute{
				Computed: true,
			},
			"vpn_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"vpn_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"vuln_installed": schema.BoolAttribute{
				Computed: true,
			},
			"vuln_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"vuln_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"ssoma_installed": schema.BoolAttribute{
				Computed: true,
			},
			"ssoma_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"ssoma_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"sb_installed": schema.BoolAttribute{
				Computed: true,
			},
			"sb_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"sb_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"sb_cloud_installed": schema.BoolAttribute{
				Computed: true,
			},
			"sb_cloud_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"sb_cloud_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"rs_installed": schema.BoolAttribute{
				Computed: true,
			},
			"rs_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"rs_hidden": schema.BoolAttribute{
				Computed: true,
			},
			"av_sig_version": schema.StringAttribute{
				Computed: true,
			},
			"av_eng_version": schema.StringAttribute{
				Computed: true,
			},
			"vuln_sig_version": schema.StringAttribute{
				Computed: true,
			},
			"vuln_eng_version": schema.StringAttribute{
				Computed: true,
			},
			"app_sig_version": schema.StringAttribute{
				Computed: true,
			},
			"app_eng_version": schema.StringAttribute{
				Computed: true,
			},
			"rs_sig_version": schema.StringAttribute{
				Computed: true,
			},
			"rs_eng_version": schema.StringAttribute{
				Computed: true,
			},
			"av_last_scan_type": schema.Float64Attribute{
				Computed: true,
			},
			"av_last_scan_date": schema.StringAttribute{
				Computed: true,
			},
			"av_last_full_scan_date": schema.StringAttribute{
				Computed: true,
			},
			"av_last_cancelled_scan_type": schema.Float64Attribute{
				Computed: true,
			},
			"av_last_cancelled_scan_date": schema.StringAttribute{
				Computed: true,
			},
			"av_scan_scheduled": schema.BoolAttribute{
				Computed: true,
			},
			"av_next_sch_type": schema.Float64Attribute{
				Computed: true,
			},
			"av_next_scan_on": schema.Float64Attribute{
				Computed: true,
			},
			"av_next_scan_hour": schema.Float64Attribute{
				Computed: true,
			},
			"av_next_scan_min": schema.Float64Attribute{
				Computed: true,
			},
			"av_next_scan_type": schema.Float64Attribute{
				Computed: true,
			},
			"is_av_scanning": schema.BoolAttribute{
				Computed: true,
			},
			"last_vuln_scan": schema.Float64Attribute{
				Computed: true,
			},
			"vuln_scan_status": schema.StringAttribute{
				Computed: true,
			},
			"vuln_next_scheduled": schema.BoolAttribute{
				Computed: true,
			},
			"vuln_next_sch_type": schema.Float64Attribute{
				Computed: true,
			},
			"vuln_next_scan_on": schema.Float64Attribute{
				Computed: true,
			},
			"vuln_next_start_hour": schema.Float64Attribute{
				Computed: true,
			},
			"vuln_next_start_min": schema.Float64Attribute{
				Computed: true,
			},
			"is_vuln_scanning": schema.BoolAttribute{
				Computed: true,
			},
			"av_events_count": schema.Float64Attribute{
				Computed: true,
			},
			"sb_events_count": schema.Float64Attribute{
				Computed: true,
			},
			"fw_events_count": schema.Float64Attribute{
				Computed: true,
			},
			"wf_events_count": schema.Float64Attribute{
				Computed: true,
			},
			"vuln_events_count": schema.Float64Attribute{
				Computed: true,
			},
			"sys_events_count": schema.Float64Attribute{
				Computed: true,
			},
			"vuln_events_max_severity": schema.Float64Attribute{
				Computed: true,
			},
			"classification_importance_tag_id": schema.Float64Attribute{
				Computed: true,
			},
			"forensics_enabled": schema.BoolAttribute{
				Computed: true,
			},
			"client_user_id": schema.Float64Attribute{
				Validators: []validator.Float64{
					float64validatorwarning.AtLeast(1),
				},
				MarkdownDescription: "The client user ID of the endpoint.\nValue at least 1.",
				Required:            true,
			},
			"classification_tags": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed: true,
						},
						"name": schema.StringAttribute{
							Computed: true,
						},
					},
				},
				Computed: true,
			},
			"compliance_verification_tags": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed: true,
						},
						"name": schema.StringAttribute{
							Computed: true,
						},
					},
				},
				Computed: true,
			},
			"conn_details": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"intf_name": schema.StringAttribute{
							Computed: true,
						},
						"collapsed": schema.BoolAttribute{
							Computed: true,
						},
						"icon": schema.StringAttribute{
							Computed: true,
						},
						"connected_icon": schema.StringAttribute{
							Computed: true,
						},
						"connected_icon_color": schema.StringAttribute{
							Computed: true,
						},
						"active": schema.BoolAttribute{
							Computed: true,
						},
						"ssid": schema.StringAttribute{
							Computed: true,
						},
						"connections": schema.SingleNestedAttribute{
							Attributes: map[string]schema.Attribute{
								"ip_address": schema.StringAttribute{
									Computed: true,
								},
								"gateway": schema.StringAttribute{
									Computed: true,
								},
								"mac": schema.StringAttribute{
									Computed: true,
								},
								"gateway_mac": schema.StringAttribute{
									Computed: true,
								},
							},
							Computed: true,
						},
					},
				},
				Computed: true,
			},
			"hardware_details": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"model": schema.StringAttribute{
						Computed: true,
					},
					"vendor": schema.StringAttribute{
						Computed: true,
					},
					"cpu": schema.StringAttribute{
						Computed: true,
					},
					"ram": schema.StringAttribute{
						Computed: true,
					},
					"s_n": schema.StringAttribute{
						Computed: true,
					},
					"hdd": schema.StringAttribute{
						Computed: true,
					},
				},
				Computed: true,
			},
			"forensics": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"guid": schema.StringAttribute{
						Computed: true,
					},
					"status": schema.StringAttribute{
						Computed: true,
					},
					"verdict": schema.StringAttribute{
						Computed: true,
					},
					"report_url": schema.StringAttribute{
						Computed: true,
					},
					"completion_time": schema.StringAttribute{
						Computed: true,
					},
					"update_time": schema.StringAttribute{
						Computed: true,
					},
					"fsr_task_id": schema.Float64Attribute{
						Computed: true,
					},
				},
				Computed: true,
			},
		},
	}
}

func (r *datasourceEndpointsClientUserDetail) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
	r.resourceName = "fortisase_endpoints_client_user_detail"
}

func (r *datasourceEndpointsClientUserDetail) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	diags := &resp.Diagnostics
	var data datasourceEndpointsClientUserDetailModel

	// Read Terraform prior config data into the model
	diags.Append(req.Config.Get(ctx, &data)...)

	if diags.HasError() {
		return
	}

	mkey := data.ClientUserId.ValueFloat64()

	c := r.fortiClient.Client
	var input_model forticlient.InputModel
	input_model.Mkey = mkey
	input_model.URLParams = *(data.getURLObjectEndpointsClientUserDetail(ctx, "read", diags))

	read_output, err := c.ReadEndpointsClientUserDetails(&input_model)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Error to read data source %s: %v", r.resourceName, err),
			getErrorDetail(&input_model, read_output),
		)
		return
	}

	diags.Append(data.refreshEndpointsClientUserDetail(ctx, read_output)...)
	if diags.HasError() {
		return
	}

	diags.Append(resp.State.Set(ctx, &data)...)
}

func (m *datasourceEndpointsClientUserDetailModel) refreshEndpointsClientUserDetail(ctx context.Context, o map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	if o == nil {
		return diags
	}

	if v, ok := o["deviceId"]; ok {
		m.DeviceId = parseFloat64Value(v)
	}

	if v, ok := o["host"]; ok {
		m.Host = parseStringValue(v)
	}

	if v, ok := o["alias"]; ok {
		m.Alias = parseStringValue(v)
	}

	if v, ok := o["owner"]; ok {
		m.Owner = parseStringValue(v)
	}

	if v, ok := o["name"]; ok {
		m.Name = parseStringValue(v)
	}

	if v, ok := o["ipAddr"]; ok {
		m.IpAddr = parseStringValue(v)
	}

	if v, ok := o["publicIpAddr"]; ok {
		m.PublicIpAddr = parseStringValue(v)
	}

	if v, ok := o["macAddr"]; ok {
		m.MacAddr = parseStringValue(v)
	}

	if v, ok := o["osVersion"]; ok {
		m.OsVersion = parseStringValue(v)
	}

	if v, ok := o["osServicePack"]; ok {
		m.OsServicePack = parseStringValue(v)
	}

	if v, ok := o["distinguishedName"]; ok {
		m.DistinguishedName = parseStringValue(v)
	}

	if v, ok := o["groupTag"]; ok {
		m.GroupTag = parseStringValue(v)
	}

	if v, ok := o["sn"]; ok {
		m.Sn = parseStringValue(v)
	}

	if v, ok := o["model"]; ok {
		m.Model = parseStringValue(v)
	}

	if v, ok := o["vendor"]; ok {
		m.Vendor = parseStringValue(v)
	}

	if v, ok := o["cpu"]; ok {
		m.Cpu = parseStringValue(v)
	}

	if v, ok := o["memory"]; ok {
		m.Memory = parseStringValue(v)
	}

	if v, ok := o["hdd"]; ok {
		m.Hdd = parseFloat64Value(v)
	}

	if v, ok := o["groupId"]; ok {
		m.GroupId = parseFloat64Value(v)
	}

	if v, ok := o["groupName"]; ok {
		m.GroupName = parseStringValue(v)
	}

	if v, ok := o["origGroupName"]; ok {
		m.OrigGroupName = parseStringValue(v)
	}

	if v, ok := o["origGroupId"]; ok {
		m.OrigGroupId = parseFloat64Value(v)
	}

	if v, ok := o["domainId"]; ok {
		m.DomainId = parseFloat64Value(v)
	}

	if v, ok := o["installerName"]; ok {
		m.InstallerName = parseStringValue(v)
	}

	if v, ok := o["deploymentState"]; ok {
		m.DeploymentState = parseFloat64Value(v)
	}

	if v, ok := o["scheduledInstallTime"]; ok {
		m.ScheduledInstallTime = parseStringValue(v)
	}

	if v, ok := o["installationState"]; ok {
		m.InstallationState = parseFloat64Value(v)
	}

	if v, ok := o["deploymentStateTime"]; ok {
		m.DeploymentStateTime = parseStringValue(v)
	}

	if v, ok := o["deploymentStateData"]; ok {
		m.DeploymentStateData = parseStringValue(v)
	}

	if v, ok := o["forticlientId"]; ok {
		m.ForticlientId = parseFloat64Value(v)
	}

	if v, ok := o["uid"]; ok {
		m.Uid = parseStringValue(v)
	}

	if v, ok := o["caps"]; ok {
		m.Caps = parseFloat64Value(v)
	}

	if v, ok := o["fctSn"]; ok {
		m.FctSn = parseStringValue(v)
	}

	if v, ok := o["fgtSn"]; ok {
		m.FgtSn = parseStringValue(v)
	}

	if v, ok := o["lastSeen"]; ok {
		m.LastSeen = parseFloat64Value(v)
	}

	if v, ok := o["deregister"]; ok {
		m.Deregister = parseFloat64Value(v)
	}

	if v, ok := o["runCmd"]; ok {
		m.RunCmd = parseFloat64Value(v)
	}

	if v, ok := o["quarantineMessage"]; ok {
		m.QuarantineMessage = parseStringValue(v)
	}

	if v, ok := o["isInstalled"]; ok {
		m.IsInstalled = parseBoolValue(v)
	}

	if v, ok := o["isManaged"]; ok {
		m.IsManaged = parseBoolValue(v)
	}

	if v, ok := o["isMigrating"]; ok {
		m.IsMigrating = parseBoolValue(v)
	}

	if v, ok := o["isEmsRegistered"]; ok {
		m.IsEmsRegistered = parseBoolValue(v)
	}

	if v, ok := o["isEmsOnline"]; ok {
		m.IsEmsOnline = parseBoolValue(v)
	}

	if v, ok := o["isEmsOnnet"]; ok {
		m.IsEmsOnnet = parseBoolValue(v)
	}

	if v, ok := o["isExcluded"]; ok {
		m.IsExcluded = parseFloat64Value(v)
	}

	if v, ok := o["isQuarantined"]; ok {
		m.IsQuarantined = parseFloat64Value(v)
	}

	if v, ok := o["quarantineAccessCode"]; ok {
		m.QuarantineAccessCode = parseStringValue(v)
	}

	if v, ok := o["fctVersion"]; ok {
		m.FctVersion = parseStringValue(v)
	}

	if v, ok := o["comparableFctVersion"]; ok {
		m.ComparableFctVersion = parseFloat64Value(v)
	}

	if v, ok := o["userDomain"]; ok {
		m.UserDomain = parseStringValue(v)
	}

	if v, ok := o["service"]; ok {
		m.Service = parseStringValue(v)
	}

	if v, ok := o["profileName"]; ok {
		m.ProfileName = parseStringValue(v)
	}

	if v, ok := o["ipListName"]; ok {
		m.IpListName = parseStringValue(v)
	}

	if v, ok := o["endpointPolicyName"]; ok {
		m.EndpointPolicyName = parseStringValue(v)
	}

	if v, ok := o["endpointPolicyId"]; ok {
		m.EndpointPolicyId = parseFloat64Value(v)
	}

	if v, ok := o["isIpListSynced"]; ok {
		m.IsIpListSynced = parseBoolValue(v)
	}

	if v, ok := o["ztnaEnabled"]; ok {
		m.ZtnaEnabled = parseBoolValue(v)
	}

	if v, ok := o["ztnaSerial"]; ok {
		m.ZtnaSerial = parseStringValue(v)
	}

	if v, ok := o["avInstalled"]; ok {
		m.AvInstalled = parseBoolValue(v)
	}

	if v, ok := o["avEnabled"]; ok {
		m.AvEnabled = parseBoolValue(v)
	}

	if v, ok := o["avHidden"]; ok {
		m.AvHidden = parseBoolValue(v)
	}

	if v, ok := o["rtpInstalled"]; ok {
		m.RtpInstalled = parseBoolValue(v)
	}

	if v, ok := o["rtpEnabled"]; ok {
		m.RtpEnabled = parseBoolValue(v)
	}

	if v, ok := o["rtpHidden"]; ok {
		m.RtpHidden = parseBoolValue(v)
	}

	if v, ok := o["aeInstalled"]; ok {
		m.AeInstalled = parseBoolValue(v)
	}

	if v, ok := o["aeEnabled"]; ok {
		m.AeEnabled = parseBoolValue(v)
	}

	if v, ok := o["aeHidden"]; ok {
		m.AeHidden = parseBoolValue(v)
	}

	if v, ok := o["csInstalled"]; ok {
		m.CsInstalled = parseBoolValue(v)
	}

	if v, ok := o["csEnabled"]; ok {
		m.CsEnabled = parseBoolValue(v)
	}

	if v, ok := o["csHidden"]; ok {
		m.CsHidden = parseBoolValue(v)
	}

	if v, ok := o["rmInstalled"]; ok {
		m.RmInstalled = parseBoolValue(v)
	}

	if v, ok := o["rmEnabled"]; ok {
		m.RmEnabled = parseBoolValue(v)
	}

	if v, ok := o["rmHidden"]; ok {
		m.RmHidden = parseBoolValue(v)
	}

	if v, ok := o["fwInstalled"]; ok {
		m.FwInstalled = parseBoolValue(v)
	}

	if v, ok := o["fwEnabled"]; ok {
		m.FwEnabled = parseBoolValue(v)
	}

	if v, ok := o["fwHidden"]; ok {
		m.FwHidden = parseBoolValue(v)
	}

	if v, ok := o["wfInstalled"]; ok {
		m.WfInstalled = parseBoolValue(v)
	}

	if v, ok := o["wfEnabled"]; ok {
		m.WfEnabled = parseBoolValue(v)
	}

	if v, ok := o["wfHidden"]; ok {
		m.WfHidden = parseBoolValue(v)
	}

	if v, ok := o["vpnInstalled"]; ok {
		m.VpnInstalled = parseBoolValue(v)
	}

	if v, ok := o["vpnEnabled"]; ok {
		m.VpnEnabled = parseBoolValue(v)
	}

	if v, ok := o["vpnHidden"]; ok {
		m.VpnHidden = parseBoolValue(v)
	}

	if v, ok := o["vulnInstalled"]; ok {
		m.VulnInstalled = parseBoolValue(v)
	}

	if v, ok := o["vulnEnabled"]; ok {
		m.VulnEnabled = parseBoolValue(v)
	}

	if v, ok := o["vulnHidden"]; ok {
		m.VulnHidden = parseBoolValue(v)
	}

	if v, ok := o["ssomaInstalled"]; ok {
		m.SsomaInstalled = parseBoolValue(v)
	}

	if v, ok := o["ssomaEnabled"]; ok {
		m.SsomaEnabled = parseBoolValue(v)
	}

	if v, ok := o["ssomaHidden"]; ok {
		m.SsomaHidden = parseBoolValue(v)
	}

	if v, ok := o["sbInstalled"]; ok {
		m.SbInstalled = parseBoolValue(v)
	}

	if v, ok := o["sbEnabled"]; ok {
		m.SbEnabled = parseBoolValue(v)
	}

	if v, ok := o["sbHidden"]; ok {
		m.SbHidden = parseBoolValue(v)
	}

	if v, ok := o["sbCloudInstalled"]; ok {
		m.SbCloudInstalled = parseBoolValue(v)
	}

	if v, ok := o["sbCloudEnabled"]; ok {
		m.SbCloudEnabled = parseBoolValue(v)
	}

	if v, ok := o["sbCloudHidden"]; ok {
		m.SbCloudHidden = parseBoolValue(v)
	}

	if v, ok := o["rsInstalled"]; ok {
		m.RsInstalled = parseBoolValue(v)
	}

	if v, ok := o["rsEnabled"]; ok {
		m.RsEnabled = parseBoolValue(v)
	}

	if v, ok := o["rsHidden"]; ok {
		m.RsHidden = parseBoolValue(v)
	}

	if v, ok := o["avSigVersion"]; ok {
		m.AvSigVersion = parseStringValue(v)
	}

	if v, ok := o["avEngVersion"]; ok {
		m.AvEngVersion = parseStringValue(v)
	}

	if v, ok := o["vulnSigVersion"]; ok {
		m.VulnSigVersion = parseStringValue(v)
	}

	if v, ok := o["vulnEngVersion"]; ok {
		m.VulnEngVersion = parseStringValue(v)
	}

	if v, ok := o["appSigVersion"]; ok {
		m.AppSigVersion = parseStringValue(v)
	}

	if v, ok := o["appEngVersion"]; ok {
		m.AppEngVersion = parseStringValue(v)
	}

	if v, ok := o["rsSigVersion"]; ok {
		m.RsSigVersion = parseStringValue(v)
	}

	if v, ok := o["rsEngVersion"]; ok {
		m.RsEngVersion = parseStringValue(v)
	}

	if v, ok := o["avLastScanType"]; ok {
		m.AvLastScanType = parseFloat64Value(v)
	}

	if v, ok := o["avLastScanDate"]; ok {
		m.AvLastScanDate = parseStringValue(v)
	}

	if v, ok := o["avLastFullScanDate"]; ok {
		m.AvLastFullScanDate = parseStringValue(v)
	}

	if v, ok := o["avLastCancelledScanType"]; ok {
		m.AvLastCancelledScanType = parseFloat64Value(v)
	}

	if v, ok := o["avLastCancelledScanDate"]; ok {
		m.AvLastCancelledScanDate = parseStringValue(v)
	}

	if v, ok := o["avScanScheduled"]; ok {
		m.AvScanScheduled = parseBoolValue(v)
	}

	if v, ok := o["avNextSchType"]; ok {
		m.AvNextSchType = parseFloat64Value(v)
	}

	if v, ok := o["avNextScanOn"]; ok {
		m.AvNextScanOn = parseFloat64Value(v)
	}

	if v, ok := o["avNextScanHour"]; ok {
		m.AvNextScanHour = parseFloat64Value(v)
	}

	if v, ok := o["avNextScanMin"]; ok {
		m.AvNextScanMin = parseFloat64Value(v)
	}

	if v, ok := o["avNextScanType"]; ok {
		m.AvNextScanType = parseFloat64Value(v)
	}

	if v, ok := o["isAvScanning"]; ok {
		m.IsAvScanning = parseBoolValue(v)
	}

	if v, ok := o["lastVulnScan"]; ok {
		m.LastVulnScan = parseFloat64Value(v)
	}

	if v, ok := o["vulnScanStatus"]; ok {
		m.VulnScanStatus = parseStringValue(v)
	}

	if v, ok := o["vulnNextScheduled"]; ok {
		m.VulnNextScheduled = parseBoolValue(v)
	}

	if v, ok := o["vulnNextSchType"]; ok {
		m.VulnNextSchType = parseFloat64Value(v)
	}

	if v, ok := o["vulnNextScanOn"]; ok {
		m.VulnNextScanOn = parseFloat64Value(v)
	}

	if v, ok := o["vulnNextStartHour"]; ok {
		m.VulnNextStartHour = parseFloat64Value(v)
	}

	if v, ok := o["vulnNextStartMin"]; ok {
		m.VulnNextStartMin = parseFloat64Value(v)
	}

	if v, ok := o["isVulnScanning"]; ok {
		m.IsVulnScanning = parseBoolValue(v)
	}

	if v, ok := o["avEventsCount"]; ok {
		m.AvEventsCount = parseFloat64Value(v)
	}

	if v, ok := o["sbEventsCount"]; ok {
		m.SbEventsCount = parseFloat64Value(v)
	}

	if v, ok := o["fwEventsCount"]; ok {
		m.FwEventsCount = parseFloat64Value(v)
	}

	if v, ok := o["wfEventsCount"]; ok {
		m.WfEventsCount = parseFloat64Value(v)
	}

	if v, ok := o["vulnEventsCount"]; ok {
		m.VulnEventsCount = parseFloat64Value(v)
	}

	if v, ok := o["sysEventsCount"]; ok {
		m.SysEventsCount = parseFloat64Value(v)
	}

	if v, ok := o["vulnEventsMaxSeverity"]; ok {
		m.VulnEventsMaxSeverity = parseFloat64Value(v)
	}

	if v, ok := o["classificationImportanceTagId"]; ok {
		m.ClassificationImportanceTagId = parseFloat64Value(v)
	}

	if v, ok := o["classificationTags"]; ok {
		m.ClassificationTags = m.flattenEndpointsClientUserDetailClassificationTagsList(ctx, v, &diags)
	}

	if v, ok := o["complianceVerificationTags"]; ok {
		m.ComplianceVerificationTags = m.flattenEndpointsClientUserDetailComplianceVerificationTagsList(ctx, v, &diags)
	}

	if v, ok := o["connDetails"]; ok {
		m.ConnDetails = m.flattenEndpointsClientUserDetailConnDetailsList(ctx, v, &diags)
	}

	if v, ok := o["hardwareDetails"]; ok {
		m.HardwareDetails = m.HardwareDetails.flattenEndpointsClientUserDetailHardwareDetails(ctx, v, &diags)
	}

	if v, ok := o["forensics"]; ok {
		m.Forensics = m.Forensics.flattenEndpointsClientUserDetailForensics(ctx, v, &diags)
	}

	if v, ok := o["forensicsEnabled"]; ok {
		m.ForensicsEnabled = parseBoolValue(v)
	}

	return diags
}

func (data *datasourceEndpointsClientUserDetailModel) getURLObjectEndpointsClientUserDetail(ctx context.Context, ope string, diags *diag.Diagnostics) *map[string]interface{} {
	result := make(map[string]interface{})
	if !data.ClientUserId.IsNull() && !data.ClientUserId.IsUnknown() {
		result["clientUserId"] = data.ClientUserId.ValueFloat64()
	}

	return &result
}

type datasourceEndpointsClientUserDetailClassificationTagsModel struct {
	Id   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

type datasourceEndpointsClientUserDetailComplianceVerificationTagsModel struct {
	Id   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

type datasourceEndpointsClientUserDetailConnDetailsModel struct {
	IntfName           types.String                                                    `tfsdk:"intf_name"`
	Collapsed          types.Bool                                                      `tfsdk:"collapsed"`
	Icon               types.String                                                    `tfsdk:"icon"`
	ConnectedIcon      types.String                                                    `tfsdk:"connected_icon"`
	ConnectedIconColor types.String                                                    `tfsdk:"connected_icon_color"`
	Active             types.Bool                                                      `tfsdk:"active"`
	Ssid               types.String                                                    `tfsdk:"ssid"`
	Connections        *datasourceEndpointsClientUserDetailConnDetailsConnectionsModel `tfsdk:"connections"`
}

type datasourceEndpointsClientUserDetailConnDetailsConnectionsModel struct {
	IpAddress  types.String `tfsdk:"ip_address"`
	Gateway    types.String `tfsdk:"gateway"`
	Mac        types.String `tfsdk:"mac"`
	GatewayMac types.String `tfsdk:"gateway_mac"`
}

type datasourceEndpointsClientUserDetailHardwareDetailsModel struct {
	Model  types.String `tfsdk:"model"`
	Vendor types.String `tfsdk:"vendor"`
	Cpu    types.String `tfsdk:"cpu"`
	Ram    types.String `tfsdk:"ram"`
	SN     types.String `tfsdk:"s_n"`
	Hdd    types.String `tfsdk:"hdd"`
}

type datasourceEndpointsClientUserDetailForensicsModel struct {
	Guid           types.String  `tfsdk:"guid"`
	Status         types.String  `tfsdk:"status"`
	Verdict        types.String  `tfsdk:"verdict"`
	ReportUrl      types.String  `tfsdk:"report_url"`
	CompletionTime types.String  `tfsdk:"completion_time"`
	UpdateTime     types.String  `tfsdk:"update_time"`
	FsrTaskId      types.Float64 `tfsdk:"fsr_task_id"`
}

func (m *datasourceEndpointsClientUserDetailClassificationTagsModel) flattenEndpointsClientUserDetailClassificationTags(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceEndpointsClientUserDetailClassificationTagsModel {
	if input == nil {
		return &datasourceEndpointsClientUserDetailClassificationTagsModel{}
	}
	if m == nil {
		m = &datasourceEndpointsClientUserDetailClassificationTagsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["id"]; ok {
		m.Id = parseStringValue(v)
	}

	if v, ok := o["name"]; ok {
		m.Name = parseStringValue(v)
	}

	return m
}

func (s *datasourceEndpointsClientUserDetailModel) flattenEndpointsClientUserDetailClassificationTagsList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []datasourceEndpointsClientUserDetailClassificationTagsModel {
	if o == nil {
		return []datasourceEndpointsClientUserDetailClassificationTagsModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument classification_tags is not type of []interface{}.", "")
		return []datasourceEndpointsClientUserDetailClassificationTagsModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []datasourceEndpointsClientUserDetailClassificationTagsModel{}
	}

	values := make([]datasourceEndpointsClientUserDetailClassificationTagsModel, len(l))
	for i, ele := range l {
		var m datasourceEndpointsClientUserDetailClassificationTagsModel
		if i < len(s.ClassificationTags) {
			m = s.ClassificationTags[i]
		}
		values[i] = *m.flattenEndpointsClientUserDetailClassificationTags(ctx, ele, diags)
	}

	return values
}

func (m *datasourceEndpointsClientUserDetailComplianceVerificationTagsModel) flattenEndpointsClientUserDetailComplianceVerificationTags(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceEndpointsClientUserDetailComplianceVerificationTagsModel {
	if input == nil {
		return &datasourceEndpointsClientUserDetailComplianceVerificationTagsModel{}
	}
	if m == nil {
		m = &datasourceEndpointsClientUserDetailComplianceVerificationTagsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["id"]; ok {
		m.Id = parseStringValue(v)
	}

	if v, ok := o["name"]; ok {
		m.Name = parseStringValue(v)
	}

	return m
}

func (s *datasourceEndpointsClientUserDetailModel) flattenEndpointsClientUserDetailComplianceVerificationTagsList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []datasourceEndpointsClientUserDetailComplianceVerificationTagsModel {
	if o == nil {
		return []datasourceEndpointsClientUserDetailComplianceVerificationTagsModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument compliance_verification_tags is not type of []interface{}.", "")
		return []datasourceEndpointsClientUserDetailComplianceVerificationTagsModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []datasourceEndpointsClientUserDetailComplianceVerificationTagsModel{}
	}

	values := make([]datasourceEndpointsClientUserDetailComplianceVerificationTagsModel, len(l))
	for i, ele := range l {
		var m datasourceEndpointsClientUserDetailComplianceVerificationTagsModel
		if i < len(s.ComplianceVerificationTags) {
			m = s.ComplianceVerificationTags[i]
		}
		values[i] = *m.flattenEndpointsClientUserDetailComplianceVerificationTags(ctx, ele, diags)
	}

	return values
}

func (m *datasourceEndpointsClientUserDetailConnDetailsModel) flattenEndpointsClientUserDetailConnDetails(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceEndpointsClientUserDetailConnDetailsModel {
	if input == nil {
		return &datasourceEndpointsClientUserDetailConnDetailsModel{}
	}
	if m == nil {
		m = &datasourceEndpointsClientUserDetailConnDetailsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["intfName"]; ok {
		m.IntfName = parseStringValue(v)
	}

	if v, ok := o["collapsed"]; ok {
		m.Collapsed = parseBoolValue(v)
	}

	if v, ok := o["icon"]; ok {
		m.Icon = parseStringValue(v)
	}

	if v, ok := o["connectedIcon"]; ok {
		m.ConnectedIcon = parseStringValue(v)
	}

	if v, ok := o["connectedIconColor"]; ok {
		m.ConnectedIconColor = parseStringValue(v)
	}

	if v, ok := o["active"]; ok {
		m.Active = parseBoolValue(v)
	}

	if v, ok := o["ssid"]; ok {
		m.Ssid = parseStringValue(v)
	}

	if v, ok := o["connections"]; ok {
		m.Connections = m.Connections.flattenEndpointsClientUserDetailConnDetailsConnections(ctx, v, diags)
	}

	return m
}

func (s *datasourceEndpointsClientUserDetailModel) flattenEndpointsClientUserDetailConnDetailsList(ctx context.Context, o interface{}, diags *diag.Diagnostics) []datasourceEndpointsClientUserDetailConnDetailsModel {
	if o == nil {
		return []datasourceEndpointsClientUserDetailConnDetailsModel{}
	}

	var l []interface{}
	switch v := o.(type) {
	case []interface{}:
		l = v
	case map[string]interface{}:
		l = []interface{}{v}
	default:
		diags.AddError("Argument conn_details is not type of []interface{}.", "")
		return []datasourceEndpointsClientUserDetailConnDetailsModel{}
	}

	if len(l) == 0 || l[0] == nil {
		return []datasourceEndpointsClientUserDetailConnDetailsModel{}
	}

	values := make([]datasourceEndpointsClientUserDetailConnDetailsModel, len(l))
	for i, ele := range l {
		var m datasourceEndpointsClientUserDetailConnDetailsModel
		if i < len(s.ConnDetails) {
			m = s.ConnDetails[i]
		}
		values[i] = *m.flattenEndpointsClientUserDetailConnDetails(ctx, ele, diags)
	}

	return values
}

func (m *datasourceEndpointsClientUserDetailConnDetailsConnectionsModel) flattenEndpointsClientUserDetailConnDetailsConnections(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceEndpointsClientUserDetailConnDetailsConnectionsModel {
	if input == nil {
		return &datasourceEndpointsClientUserDetailConnDetailsConnectionsModel{}
	}
	if m == nil {
		m = &datasourceEndpointsClientUserDetailConnDetailsConnectionsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["ip address"]; ok {
		m.IpAddress = parseStringValue(v)
	}

	if v, ok := o["gateway"]; ok {
		m.Gateway = parseStringValue(v)
	}

	if v, ok := o["mac"]; ok {
		m.Mac = parseStringValue(v)
	}

	if v, ok := o["gateway mac"]; ok {
		m.GatewayMac = parseStringValue(v)
	}

	return m
}

func (m *datasourceEndpointsClientUserDetailHardwareDetailsModel) flattenEndpointsClientUserDetailHardwareDetails(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceEndpointsClientUserDetailHardwareDetailsModel {
	if input == nil {
		return &datasourceEndpointsClientUserDetailHardwareDetailsModel{}
	}
	if m == nil {
		m = &datasourceEndpointsClientUserDetailHardwareDetailsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["model"]; ok {
		m.Model = parseStringValue(v)
	}

	if v, ok := o["vendor"]; ok {
		m.Vendor = parseStringValue(v)
	}

	if v, ok := o["cpu"]; ok {
		m.Cpu = parseStringValue(v)
	}

	if v, ok := o["ram"]; ok {
		m.Ram = parseStringValue(v)
	}

	if v, ok := o["s/n"]; ok {
		m.SN = parseStringValue(v)
	}

	if v, ok := o["hdd"]; ok {
		m.Hdd = parseStringValue(v)
	}

	return m
}

func (m *datasourceEndpointsClientUserDetailForensicsModel) flattenEndpointsClientUserDetailForensics(ctx context.Context, input interface{}, diags *diag.Diagnostics) *datasourceEndpointsClientUserDetailForensicsModel {
	if input == nil {
		return &datasourceEndpointsClientUserDetailForensicsModel{}
	}
	if m == nil {
		m = &datasourceEndpointsClientUserDetailForensicsModel{}
	}
	o := input.(map[string]interface{})
	if v, ok := o["guid"]; ok {
		m.Guid = parseStringValue(v)
	}

	if v, ok := o["status"]; ok {
		m.Status = parseStringValue(v)
	}

	if v, ok := o["verdict"]; ok {
		m.Verdict = parseStringValue(v)
	}

	if v, ok := o["reportUrl"]; ok {
		m.ReportUrl = parseStringValue(v)
	}

	if v, ok := o["completionTime"]; ok {
		m.CompletionTime = parseStringValue(v)
	}

	if v, ok := o["updateTime"]; ok {
		m.UpdateTime = parseStringValue(v)
	}

	if v, ok := o["fsrTaskId"]; ok {
		m.FsrTaskId = parseFloat64Value(v)
	}

	return m
}
