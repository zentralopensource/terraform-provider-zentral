package provider

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestValidateMDMDEPEnrollmentAuthentication(t *testing.T) {
	null := types.BoolNull()
	yes := types.BoolValue(true)
	no := types.BoolValue(false)
	unknown := types.BoolUnknown()
	unset := types.StringNull()
	pattern := types.StringValue("$REALM_USER.EMAIL_PREFIX")
	unknownPattern := types.StringUnknown()
	missingPattern := "Missing MDM DEP enrollment setup_assistant_username_pattern at authentication.setup_assistant_username_pattern"
	invalidPattern := "Invalid MDM DEP enrollment setup_assistant_username_pattern at authentication.setup_assistant_username_pattern"
	invalidAdmin := "Invalid MDM DEP enrollment setup_assistant_user_is_admin at authentication.setup_assistant_user_is_admin"

	authentication := func(use types.Bool, isAdmin types.Bool, usernamePattern types.String) types.Object {
		return types.ObjectValueMust(mdeAuthenticationAttrTypes, map[string]attr.Value{
			"realm_uuid":                       types.StringValue("0f5f79ef-0571-43f7-a698-b25bdcbd418b"),
			"use_for_setup_assistant_user":     use,
			"setup_assistant_user_is_admin":    isAdmin,
			"setup_assistant_username_pattern": usernamePattern,
		})
	}

	tests := []struct {
		name           string
		authentication types.Object
		wantErrors     []string
	}{
		{"no authentication", types.ObjectNull(mdeAuthenticationAttrTypes), nil},
		{"unknown authentication", types.ObjectUnknown(mdeAuthenticationAttrTypes), nil},
		{"used, defaults", authentication(yes, null, pattern), nil},
		{"used, not admin", authentication(yes, no, pattern), nil},
		{"used, no pattern", authentication(yes, null, unset), []string{missingPattern}},
		{"used, unknown pattern", authentication(yes, null, unknownPattern), nil},
		{"not used, defaults", authentication(no, null, unset), nil},
		{"not used, not admin", authentication(no, no, unset), nil},
		{"not used, pattern", authentication(no, null, pattern), []string{invalidPattern}},
		{"not used, admin", authentication(no, yes, unset), []string{invalidAdmin}},
		{"not used, admin and pattern", authentication(no, yes, pattern), []string{invalidPattern, invalidAdmin}},
		{"not used, unknown values", authentication(no, unknown, unknownPattern), nil},
		{"unknown use, no pattern", authentication(unknown, null, unset), nil},
		{"unknown use, admin and pattern", authentication(unknown, yes, pattern), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateMDMDEPEnrollmentAuthentication(&diags, tt.authentication)
			var got []string
			for _, d := range diags.Errors() {
				if d, ok := d.(diag.DiagnosticWithPath); ok {
					got = append(got, d.Summary()+" at "+d.Path().String())
				}
			}
			if strings.Join(got, "\n") != strings.Join(tt.wantErrors, "\n") {
				t.Fatalf("got %q, want %q", got, tt.wantErrors)
			}
		})
	}
}

// The combinations Zentral refuses are refused in the plan, before any request.
func TestMDMDEPEnrollmentAuthenticationValidation(t *testing.T) {
	server := newOlderZentralServer(t)

	step := func(attributes string, expectError string) resource.TestStep {
		return resource.TestStep{
			Config: testOlderZentralProviderConfig(server) + fmt.Sprintf(`
resource "zentral_mdm_dep_enrollment" "test" {
  display_name        = "test"
  push_certificate_id = 1
  scep_issuer_id      = "59a1bd2b-9cd3-4f4e-a138-6c8642f45cf3"
  enrollment = {
    meta_business_unit_id = 1
  }
  authentication = {
    realm_uuid = "0f5f79ef-0571-43f7-a698-b25bdcbd418b"
    %s
  }
  profile = {
    virtual_server_id = 1
    name              = "test"
  }
}
`, attributes),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(expectError),
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			step(`use_for_setup_assistant_user = true`,
				`Missing\s+MDM\s+DEP\s+enrollment\s+setup_assistant_username_pattern`),
			step(`
    use_for_setup_assistant_user     = false
    setup_assistant_username_pattern = "$REALM_USER.EMAIL_PREFIX"
`, `Invalid\s+MDM\s+DEP\s+enrollment\s+setup_assistant_username_pattern`),
			step(`
    use_for_setup_assistant_user  = false
    setup_assistant_user_is_admin = true
`, `Invalid\s+MDM\s+DEP\s+enrollment\s+setup_assistant_user_is_admin`),
		},
	})
}
