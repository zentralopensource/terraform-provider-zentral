package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccTurboFileExportResource(t *testing.T) {
	name := acctest.RandString(12)
	resourceName := "zentral_turbo_file_export.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Refused before any API call
			{
				Config:      testAccTurboFileExportResourceConfigTooSmall(name),
				ExpectError: regexp.MustCompile(`(?s)max_size.*between 1048576 and 524288000`),
			},
			// Create and Read with defaults
			{
				Config: testAccTurboFileExportResourceConfigBare(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						resourceName, "name", name),
					resource.TestCheckResourceAttr(
						resourceName, "description", ""),
					resource.TestCheckResourceAttr(
						resourceName, "patterns.#", "1"),
					resource.TestCheckResourceAttr(
						resourceName, "patterns.0", "/var/log/install.log*"),
					resource.TestCheckResourceAttr(
						resourceName, "max_size", "104857600"),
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
				Config: testAccTurboFileExportResourceConfigFull(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						resourceName, "name", fmt.Sprintf("%s-updated", name)),
					resource.TestCheckResourceAttr(
						resourceName, "description", "a description"),
					resource.TestCheckResourceAttr(
						resourceName, "patterns.#", "2"),
					resource.TestCheckResourceAttr(
						resourceName, "patterns.0", "/var/log/install.log*"),
					resource.TestCheckResourceAttr(
						resourceName, "patterns.1", "/Library/Logs/Munki/*.log"),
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

func testAccTurboFileExportResourceConfigTooSmall(name string) string {
	return fmt.Sprintf(`
resource "zentral_turbo_file_export" "test" {
  name     = %[1]q
  patterns = ["/var/log/install.log*"]
  max_size = 1048575
}
`, name)
}

func testAccTurboFileExportResourceConfigBare(name string) string {
	return fmt.Sprintf(`
resource "zentral_turbo_file_export" "test" {
  name     = %[1]q
  patterns = ["/var/log/install.log*"]
}
`, name)
}

func testAccTurboFileExportResourceConfigFull(name string) string {
	return fmt.Sprintf(`
resource "zentral_turbo_file_export" "test" {
  name        = "%[1]s-updated"
  description = "a description"
  patterns    = ["/var/log/install.log*", "/Library/Logs/Munki/*.log"]
  max_size    = 1048576
}
`, name)
}
