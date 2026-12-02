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

# This only defines the file export. No machine collects files until a
# one-time job schedules it, for example with the "Schedule one-time job"
# action on the page of the machine in the Zentral console, or with a POST to
# the /api/turbo/one_time_jobs/ endpoint, with the job_id of the file export.
