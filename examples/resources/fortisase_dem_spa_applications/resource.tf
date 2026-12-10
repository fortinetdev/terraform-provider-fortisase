resource "fortisase_dem_spa_application" "spa_application" {
  health_check         = "example_name" # Required since FortiSASE 26.4.1
  server               = "string"
  latency_threshold    = 10000000
  jitter_threshold     = 10000000
  packetloss_threshold = 100
  interval             = 20
  fail_time            = 1
  recovery_time        = 1

  hubs = []
}
