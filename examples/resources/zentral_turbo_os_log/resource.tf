# OS logs saved for later use. To collect one from a machine, schedule it
# with the "Schedule one-time job" action on the page of the machine in the
# Zentral console, or with a POST to the /api/turbo/one_time_jobs/ endpoint,
# with the job_id of the OS log.

# MDM: check-ins, commands, profiles and the XPC requests to mdmclient.
resource "zentral_turbo_os_log" "mdm_client" {
  name        = "MDM client"
  description = "mdmclient entries of the last day"

  predicate = trimspace(<<-EOT
    subsystem == "com.apple.ManagedClient" AND process == "mdmclient"
  EOT
  )
  last = "1d"

  # These entries compress well: 100 MiB of NDJSON is a few MB in the archive
  max_size = 104857600
}

# Software update enforcement: how softwareupdated reads the DDM declarations.
# A predicate on the process only, process == "softwareupdated", gives many
# times more entries.
resource "zentral_turbo_os_log" "software_update_ddm" {
  name        = "Software update DDM"
  description = "DDM entries of softwareupdated over the last week"

  predicate = trimspace(<<-EOT
    subsystem == "com.apple.SoftwareUpdateMacController" AND category == "DDM"
  EOT
  )
  last = "7d"
}
