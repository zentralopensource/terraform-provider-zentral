package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccTurboSysdiagnoseResource(t *testing.T) {
	name := acctest.RandString(12)
	resourceName := "zentral_turbo_sysdiagnose.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read with defaults
			{
				Config: testAccTurboSysdiagnoseResourceConfigBare(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						resourceName, "name", name),
					resource.TestCheckResourceAttr(
						resourceName, "description", ""),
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
				Config: testAccTurboSysdiagnoseResourceConfigFull(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						resourceName, "name", fmt.Sprintf("%s-updated", name)),
					resource.TestCheckResourceAttr(
						resourceName, "description", "a description"),
					// a sysdiagnose has no options, so the version never changes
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
		},
	})
}

func testAccTurboSysdiagnoseResourceConfigBare(name string) string {
	return fmt.Sprintf(`
resource "zentral_turbo_sysdiagnose" "test" {
  name = %[1]q
}
`, name)
}

func testAccTurboSysdiagnoseResourceConfigFull(name string) string {
	return fmt.Sprintf(`
resource "zentral_turbo_sysdiagnose" "test" {
  name        = "%[1]s-updated"
  description = "a description"
}
`, name)
}
