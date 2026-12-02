resource "zentral_turbo_sysdiagnose" "support" {
  name        = "Support archive"
  description = "For the support team"
}

# This only defines the sysdiagnose. No machine collects an archive until a
# one-time job schedules it, for example with the "Schedule one-time job"
# action on the page of the machine in the Zentral console, or with a POST to
# the /api/turbo/one_time_jobs/ endpoint, with the job_id of the sysdiagnose.
