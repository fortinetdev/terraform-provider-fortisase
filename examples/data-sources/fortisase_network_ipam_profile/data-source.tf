# GUI: Network -> IP management -> IPAM
# This data source is for FortiSASE 7.6. For FortiSASE 7.4, use fortisase_infra_ipam_setting.
data "fortisase_network_ipam_profile" "example" {
  primary_key = "example_ipam_profile"
}
