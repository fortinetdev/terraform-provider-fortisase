# For EMS >= 7.4, use fortisase_endpoint_ztna_tag_rule instead.
# This resource requires EMS < 7.4.
resource "fortisase_endpoint_ztna_tag" "ztna_tag" {
  primary_key = "tag_primary_key"
}
