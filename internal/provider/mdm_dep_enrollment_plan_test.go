package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/zentralopensource/goztl"
)

// The attributes left out of the authentication block follow use_for_setup_assistant_user.
func TestMDMDEPEnrollmentAuthenticationPlan(t *testing.T) {
	realmUUID := "0f5f79ef-0571-43f7-a698-b25bdcbd418b"
	pattern := "$REALM_USER.EMAIL_PREFIX"

	authentication := func(realm types.String, use types.Bool, isAdmin types.Bool, usernamePattern types.String) types.Object {
		return types.ObjectValueMust(mdeAuthenticationAttrTypes, map[string]attr.Value{
			"realm_uuid":                       realm,
			"use_for_setup_assistant_user":     use,
			"setup_assistant_user_is_admin":    isAdmin,
			"setup_assistant_username_pattern": usernamePattern,
		})
	}
	realm := types.StringValue(realmUUID)
	yes := types.BoolValue(true)
	no := types.BoolValue(false)
	unset := types.BoolNull()
	unknown := types.BoolUnknown()
	noBlock := types.ObjectNull(mdeAuthenticationAttrTypes)
	notUsed := goztl.MDMDEPEnrollment{RealmUUID: &realmUUID}
	used := goztl.MDMDEPEnrollment{RealmUUID: &realmUUID, UseRealmUser: true, RealmUserIsAdmin: true, UsernamePattern: pattern}

	tests := []struct {
		name   string
		prior  *goztl.MDMDEPEnrollment
		config types.Object
		want   types.Object
	}{
		{"create, no block", nil, noBlock, mdeAuthenticationDefault()},
		{"update, no block", &goztl.MDMDEPEnrollment{}, noBlock, mdeAuthenticationDefault()},
		{"update, block removed", &used, noBlock, mdeAuthenticationDefault()},
		{"create, not used", nil,
			authentication(realm, no, unset, types.StringNull()),
			authentication(realm, no, no, types.StringValue(""))},
		{"update, not used", &notUsed,
			authentication(realm, no, unset, types.StringNull()),
			authentication(realm, no, no, types.StringValue(""))},
		{"update, no longer used", &used,
			authentication(realm, no, unset, types.StringNull()),
			authentication(realm, no, no, types.StringValue(""))},
		{"update, now used", &notUsed,
			authentication(realm, yes, unset, types.StringValue(pattern)),
			authentication(realm, yes, yes, types.StringValue(pattern))},
		{"create, used", nil,
			authentication(realm, yes, unset, types.StringValue(pattern)),
			authentication(realm, yes, yes, types.StringValue(pattern))},
		{"update, used", &used,
			authentication(realm, yes, unset, types.StringValue(pattern)),
			authentication(realm, yes, yes, types.StringValue(pattern))},
		{"update, used, not admin", &used,
			authentication(realm, yes, no, types.StringValue(pattern)),
			authentication(realm, yes, no, types.StringValue(pattern))},
		{"update, unknown use", &notUsed,
			authentication(realm, unknown, unset, types.StringValue(pattern)),
			authentication(realm, unknown, unknown, types.StringValue(pattern))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := goztl.MDMDEPEnrollment{}
			if tt.prior != nil {
				base = *tt.prior
			}
			state := mdmDEPEnrollmentForState(&base)
			state.DisplayName = types.StringValue("before")

			config := state
			config.ID = types.Int64Null()
			config.DisplayName = types.StringValue("after")
			config.Authentication = tt.config

			var prior *mdmDEPEnrollment
			proposed := config
			if tt.prior != nil {
				prior = &state
				proposed.ID = state.ID
				proposed.Authentication = testProposedObject(state.Authentication, tt.config)
				if tt.config.IsNull() {
					proposed.Authentication = state.Authentication
				}
			}

			got := testPlanResource(t, NewMDMDEPEnrollmentResource(), prior, config, proposed)
			if !got.Authentication.Equal(tt.want) {
				t.Fatalf("got %s, want %s", got.Authentication, tt.want)
			}
		})
	}
}
