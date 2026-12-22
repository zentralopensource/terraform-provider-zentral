package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithValidateConfig = &MDMDEPEnrollmentResource{}

func (r *MDMDEPEnrollmentResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data mdmDEPEnrollment

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	validateMDMDEPEnrollmentAuthentication(&resp.Diagnostics, data.Authentication)
}

// The checks of the Zentral API, at plan time. A value that is unknown at plan is left to the API.
func validateMDMDEPEnrollmentAuthentication(diags *diag.Diagnostics, authentication types.Object) {
	if authentication.IsNull() || authentication.IsUnknown() {
		return
	}
	attributes := authentication.Attributes()
	useForSetupAssistantUser := attributes["use_for_setup_assistant_user"].(types.Bool)
	if useForSetupAssistantUser.IsNull() || useForSetupAssistantUser.IsUnknown() {
		return
	}
	userIsAdmin := attributes["setup_assistant_user_is_admin"].(types.Bool)
	usernamePattern := attributes["setup_assistant_username_pattern"].(types.String)
	authenticationPath := path.Root("authentication")

	if useForSetupAssistantUser.ValueBool() {
		if usernamePattern.IsNull() {
			diags.AddAttributeError(
				authenticationPath.AtName("setup_assistant_username_pattern"),
				"Missing MDM DEP enrollment setup_assistant_username_pattern",
				"setup_assistant_username_pattern is required when use_for_setup_assistant_user is true.",
			)
		}
		return
	}

	if !usernamePattern.IsNull() && !usernamePattern.IsUnknown() {
		diags.AddAttributeError(
			authenticationPath.AtName("setup_assistant_username_pattern"),
			"Invalid MDM DEP enrollment setup_assistant_username_pattern",
			"setup_assistant_username_pattern can only be set when use_for_setup_assistant_user is true: leave it unset.",
		)
	}

	if userIsAdmin.ValueBool() {
		diags.AddAttributeError(
			authenticationPath.AtName("setup_assistant_user_is_admin"),
			"Invalid MDM DEP enrollment setup_assistant_user_is_admin",
			"setup_assistant_user_is_admin can only be true when use_for_setup_assistant_user is true: set it to false, or leave it unset.",
		)
	}
}
