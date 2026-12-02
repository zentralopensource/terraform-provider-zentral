resource "zentral_turbo_configuration" "default" {
  name = "Default"
}

resource "zentral_turbo_sysdiagnose" "support" {
  name        = "Support archive"
  description = "For the support team"
}

# a sysdiagnose runs one time only: schedule it with a one-time job
resource "zentral_turbo_one_time_job" "support_sysdiagnose" {
  configuration_id = zentral_turbo_configuration.default.id
  job_id           = zentral_turbo_sysdiagnose.support.job_id
  serial_numbers   = ["C02XXYYZZ001"]
}
