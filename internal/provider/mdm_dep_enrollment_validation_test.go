package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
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

// The attributes left out of the authentication block follow use_for_setup_assistant_user.
func TestMDMDEPEnrollmentAuthenticationDefaults(t *testing.T) {
	server := newMDMDEPEnrollmentServer(t)
	resourceName := "zentral_mdm_dep_enrollment.test"

	config := func(authentication string) string {
		return testOlderZentralProviderConfig(server) + fmt.Sprintf(`
resource "terraform_data" "use" {
  input = true
}

resource "zentral_mdm_dep_enrollment" "test" {
  display_name        = "test"
  push_certificate_id = 1
  scep_issuer_id      = "59a1bd2b-9cd3-4f4e-a138-6c8642f45cf3"
  enrollment = {
    meta_business_unit_id = 1
  }
  %s
  profile = {
    virtual_server_id = 1
    name              = "test"
  }
}
`, authentication)
	}
	block := func(attributes string) string {
		return config(fmt.Sprintf(`
  authentication = {
    realm_uuid = "0f5f79ef-0571-43f7-a698-b25bdcbd418b"
    %s
  }
`, attributes))
	}
	check := func(use, isAdmin, usernamePattern string) resource.TestCheckFunc {
		return resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(resourceName, "authentication.use_for_setup_assistant_user", use),
			resource.TestCheckResourceAttr(resourceName, "authentication.setup_assistant_user_is_admin", isAdmin),
			resource.TestCheckResourceAttr(resourceName, "authentication.setup_assistant_username_pattern", usernamePattern),
		)
	}
	importStep := resource.TestStep{ResourceName: resourceName, ImportState: true, ImportStateVerify: true}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// use_for_setup_assistant_user only known during the first apply
			{
				Config: block(`
    use_for_setup_assistant_user     = terraform_data.use.output
    setup_assistant_username_pattern = "$REALM_USER.EMAIL_PREFIX"
`),
				Check: check("true", "true", "$REALM_USER.EMAIL_PREFIX"),
			},
			{
				Config: block(`use_for_setup_assistant_user = false`),
				Check:  check("false", "false", ""),
			},
			importStep,
			{
				Config: block(`
    use_for_setup_assistant_user     = true
    setup_assistant_username_pattern = "$REALM_USER.DEVICE_USERNAME"
`),
				Check: check("true", "true", "$REALM_USER.DEVICE_USERNAME"),
			},
			importStep,
			{
				Config: block(`
    use_for_setup_assistant_user     = true
    setup_assistant_user_is_admin    = false
    setup_assistant_username_pattern = "$REALM_USER.DEVICE_USERNAME"
`),
				Check: check("true", "false", "$REALM_USER.DEVICE_USERNAME"),
			},
			// Back to the default
			{
				Config: block(`
    use_for_setup_assistant_user     = true
    setup_assistant_username_pattern = "$REALM_USER.DEVICE_USERNAME"
`),
				Check: check("true", "true", "$REALM_USER.DEVICE_USERNAME"),
			},
			// Without an authentication block
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceName, "authentication.realm_uuid"),
					check("false", "false", ""),
				),
			},
			importStep,
		},
	})
}

// The combinations Zentral refuses are refused in the plan, before any request.
func TestMDMDEPEnrollmentAuthenticationValidation(t *testing.T) {
	server := newMDMDEPEnrollmentServer(t)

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

// newMDMDEPEnrollmentServer answers the MDM DEP enrollment endpoints with what it was sent, and
// refuses what Zentral refuses about the authentication.
func newMDMDEPEnrollmentServer(t *testing.T) *httptest.Server {
	var mu sync.Mutex
	enrollments := map[int]map[string]any{}
	nextID := 1

	const basePath = "/api/mdm/dep_enrollments/"

	write := func(w http.ResponseWriter, status int, body any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			_ = json.NewEncoder(w).Encode(body)
		}
	}
	read := func(r *http.Request, id int) (map[string]any, error) {
		var enrollment map[string]any
		if err := json.NewDecoder(r.Body).Decode(&enrollment); err != nil {
			return nil, err
		}
		useRealmUser := enrollment["use_realm_user"] == true
		if useRealmUser && enrollment["realm"] == nil {
			return nil, fmt.Errorf("use_realm_user without a realm")
		}
		if useRealmUser != (enrollment["username_pattern"] != "") {
			return nil, fmt.Errorf("username_pattern and use_realm_user do not match")
		}
		if enrollment["realm_user_is_admin"] == true && !useRealmUser {
			return nil, fmt.Errorf("realm_user_is_admin without use_realm_user")
		}
		enrollment["id"] = id
		enrollment["created_at"] = "2026-12-22T10:00:00.000000"
		enrollment["updated_at"] = "2026-12-22T10:00:00.000000"
		return enrollment, nil
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		if !strings.HasPrefix(r.URL.Path, basePath) {
			write(w, http.StatusNotFound, map[string]string{"detail": "Not found."})
			return
		}
		idPart := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, basePath), "/")

		if idPart == "" {
			if r.Method != http.MethodPost {
				write(w, http.StatusMethodNotAllowed, nil)
				return
			}
			enrollment, err := read(r, nextID)
			if err != nil {
				write(w, http.StatusBadRequest, map[string]string{"detail": err.Error()})
				return
			}
			enrollments[nextID] = enrollment
			nextID++
			write(w, http.StatusCreated, enrollment)
			return
		}

		id, err := strconv.Atoi(idPart)
		enrollment, found := enrollments[id]
		if err != nil || !found {
			write(w, http.StatusNotFound, map[string]string{"detail": "Not found."})
			return
		}
		switch r.Method {
		case http.MethodGet:
			write(w, http.StatusOK, enrollment)
		case http.MethodPut:
			updated, err := read(r, id)
			if err != nil {
				write(w, http.StatusBadRequest, map[string]string{"detail": err.Error()})
				return
			}
			enrollments[id] = updated
			write(w, http.StatusOK, updated)
		case http.MethodDelete:
			delete(enrollments, id)
			write(w, http.StatusNoContent, nil)
		default:
			write(w, http.StatusMethodNotAllowed, nil)
		}
	}))
	t.Cleanup(server.Close)
	return server
}
