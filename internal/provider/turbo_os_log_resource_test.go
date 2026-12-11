package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccTurboOSLogResource(t *testing.T) {
	name := acctest.RandString(12)
	resourceName := "zentral_turbo_os_log.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Refused before any API call
			{
				Config:      testAccTurboOSLogResourceConfigNoFilter(name),
				ExpectError: regexp.MustCompile("Set a predicate, a last, or both"),
			},
			{
				Config:      testAccTurboOSLogResourceConfigUntrimmedName(name),
				ExpectError: regexp.MustCompile("must not start or end with whitespace"),
			},
			// Create and Read with defaults
			{
				Config: testAccTurboOSLogResourceConfigBare(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						resourceName, "name", name),
					resource.TestCheckResourceAttr(
						resourceName, "description", ""),
					resource.TestCheckResourceAttr(
						resourceName, "predicate", `process == "softwareupdated"`),
					resource.TestCheckNoResourceAttr(
						resourceName, "last"),
					resource.TestCheckResourceAttr(
						resourceName, "level", "default"),
					resource.TestCheckResourceAttr(
						resourceName, "max_size", "1073741824"),
					resource.TestCheckResourceAttr(
						resourceName, "version", "1"),
					resource.TestCheckResourceAttrSet(
						resourceName, "job_id"),
				),
			},
			// ImportState
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read
			{
				Config: testAccTurboOSLogResourceConfigFull(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						resourceName, "name", fmt.Sprintf("%s-updated", name)),
					resource.TestCheckResourceAttr(
						resourceName, "description", "a description"),
					resource.TestCheckNoResourceAttr(
						resourceName, "predicate"),
					resource.TestCheckResourceAttr(
						resourceName, "last", "boot"),
					resource.TestCheckResourceAttr(
						resourceName, "level", "debug"),
					resource.TestCheckResourceAttr(
						resourceName, "max_size", "1048576"),
					// the options changed, so the version was bumped
					resource.TestCheckResourceAttr(
						resourceName, "version", "2"),
				),
			},
			// ImportState
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccTurboOSLogResourceConfigNoFilter(name string) string {
	return fmt.Sprintf(`
resource "zentral_turbo_os_log" "test" {
  name  = %[1]q
  level = "info"
}
`, name)
}

func testAccTurboOSLogResourceConfigUntrimmedName(name string) string {
	return fmt.Sprintf(`
resource "zentral_turbo_os_log" "test" {
  name      = "%[1]s "
  predicate = "process == \"softwareupdated\""
}
`, name)
}

func testAccTurboOSLogResourceConfigBare(name string) string {
	return fmt.Sprintf(`
resource "zentral_turbo_os_log" "test" {
  name      = %[1]q
  predicate = "process == \"softwareupdated\""
}
`, name)
}

func testAccTurboOSLogResourceConfigFull(name string) string {
	return fmt.Sprintf(`
resource "zentral_turbo_os_log" "test" {
  name        = "%[1]s-updated"
  description = "a description"
  last        = "boot"
  level       = "debug"
  max_size    = 1048576
}
`, name)
}
