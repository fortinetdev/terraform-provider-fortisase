# GUI: Network -> IP management -> IPAM
# This resource is for FortiSASE 7.6. For FortiSASE 7.4, use fortisase_infra_ipam_setting.
resource "fortisase_network_ipam_profile" "example" {
  primary_key = "example_ipam_profile"
  pools = [{
    subnet           = "10.100.0.0/24"
    excluded_subnets = []
  }]
}
