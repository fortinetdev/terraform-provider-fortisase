# GUI: Network -> IP management -> IPAM
# This data source is for FortiSASE 7.4. For FortiSASE 7.6, use fortisase_network_ipam_profile.
data "fortisase_infra_ipam_setting" "example" {
  primary_key = "$sase-global"
}
