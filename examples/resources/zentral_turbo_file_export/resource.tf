resource "zentral_turbo_configuration" "default" {
  name = "Default"
}

resource "zentral_turbo_file_export" "install_logs" {
  name        = "Install logs"
  description = "The installer logs and Munki's"

  # fnmatch patterns: a * stops at a /, so add one pattern for each directory level
  patterns = [
    "/var/log/install.log*",
    "/Library/Logs/Munki/*.log",
  ]

  # 50 MiB, before compression
  max_size = 52428800
}

# a file export runs one time only: schedule it with a one-time job
resource "zentral_turbo_one_time_job" "install_logs" {
  configuration_id = zentral_turbo_configuration.default.id
  job_id           = zentral_turbo_file_export.install_logs.job_id
  serial_numbers   = ["C02XXYYZZ001"]
}
