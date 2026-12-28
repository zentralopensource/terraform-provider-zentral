package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// The combinations Zentral refuses are refused in the plan, before any request.
func TestOsqueryQueryValidation(t *testing.T) {
	server := newOlderZentralServer(t)

	step := func(config string, expectError string) resource.TestStep {
		return resource.TestStep{
			Config:      testOlderZentralProviderConfig(server) + config,
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(expectError),
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			step(`
resource "zentral_osquery_query" "test" {
  name                     = "test"
  sql                      = "SELECT 'OK' AS ztl_status;"
  compliance_check_enabled = true
  tag_id                   = 1
}
`, `A\s+query\s+can\s+either\s+be\s+a\s+compliance\s+check\s+or\s+a\s+tag\s+update,\s+not\s+both`),
			step(`
resource "zentral_osquery_query" "test" {
  name                     = "test"
  sql                      = "SELECT 'OK' AS status;"
  compliance_check_enabled = true
}
`, `A\s+compliance\s+check\s+query\s+must\s+contain\s+ztl_status\s+in\s+its\s+SQL`),
			step(`
resource "zentral_osquery_query" "test" {
  name = "test"
  sql  = "SELECT 1;"
  scheduling = {
    pack_id             = 1
    interval            = 60
    log_removed_actions = true
    snapshot_mode       = true
  }
}
`, `log_removed_actions\s+and\s+snapshot_mode\s+are\s+mutually\s+exclusive`),
			step(`
resource "zentral_osquery_query" "test" {
  name                     = "test"
  sql                      = "SELECT 'OK' AS ztl_status;"
  compliance_check_enabled = true
  scheduling = {
    pack_id  = 1
    interval = 60
  }
}
`, `A\s+compliance\s+check\s+query\s+can\s+only\s+be\s+scheduled\s+in\s+snapshot\s+mode`),
			step(`
resource "zentral_osquery_query" "test" {
  name   = "test"
  sql    = "SELECT 1;"
  tag_id = 1
  scheduling = {
    pack_id       = 1
    interval      = 60
    snapshot_mode = false
  }
}
`, `A\s+tag\s+update\s+query\s+can\s+only\s+be\s+scheduled\s+in\s+snapshot\s+mode`),
		},
	})
}
