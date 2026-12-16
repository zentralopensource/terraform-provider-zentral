resource "zentral_osquery_pack" "compliance-checks" {
  name = "Compliance checks"
}

resource "zentral_osquery_query" "firewall-enabled" {
  name                     = "Firewall enabled"
  sql                      = trimspace(<<-EOT
    SELECT CASE WHEN global_state > 0 THEN 'OK' ELSE 'FAILED' END AS ztl_status
    FROM alf;
  EOT
  )
  platforms                = ["darwin"]
  compliance_check_enabled = true
  scheduling = {
    pack_id       = zentral_osquery_pack.compliance-checks.id
    interval      = 3600
    snapshot_mode = true
  }
}
