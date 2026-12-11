package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithValidateConfig = &MDMACMEIssuerResource{}

func (r *MDMACMEIssuerResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data mdmACMEIssuer

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	validateMDMACMEIssuerKey(&resp.Diagnostics, data)
}

// The checks of the Zentral API, at plan time. An unset value takes the default of the key type, which
// always passes them: each error is about a value written in the configuration, and points at it. A value
// that is unknown at plan is left to the API.
func validateMDMACMEIssuerKey(diags *diag.Diagnostics, data mdmACMEIssuer) {
	keyTypeKnown := !data.KeyType.IsNull() && !data.KeyType.IsUnknown()
	isRSA := keyTypeKnown && data.KeyType.ValueString() == tfACMEIssuerRSAKeyType
	hardwareBound := acmeIssuerHardwareBound(data.HardwareBound, data.KeyType)

	if isRSA && !data.HardwareBound.IsUnknown() && data.HardwareBound.ValueBool() {
		diags.AddAttributeError(
			path.Root("hardware_bound"),
			"Invalid MDM ACME issuer hardware_bound",
			"An RSA key cannot be hardware bound: set hardware_bound to false, or leave it unset.",
		)
	}

	// An unset attest follows hardware_bound: only a written attest = true can conflict.
	if !data.Attest.IsUnknown() && data.Attest.ValueBool() && !hardwareBound.IsUnknown() && !hardwareBound.ValueBool() {
		detail := "attest needs a hardware-bound key: set hardware_bound to true, or attest to false."
		if isRSA {
			detail = "An RSA key cannot be attested: set attest to false, or leave it unset."
		}
		diags.AddAttributeError(path.Root("attest"), "Invalid MDM ACME issuer attest", detail)
	}

	if !keyTypeKnown || data.KeySize.IsNull() || data.KeySize.IsUnknown() {
		return
	}
	keySize := data.KeySize.ValueInt64()

	if isRSA {
		if keySize < 1024 || keySize > 4096 || keySize%8 != 0 {
			diags.AddAttributeError(
				path.Root("key_size"),
				"Invalid MDM ACME issuer key_size",
				"An RSA key_size must be a multiple of 8 from 1024 through 4096.",
			)
		}
		return
	}

	switch {
	case !hardwareBound.IsUnknown() && hardwareBound.ValueBool():
		if keySize != 256 && keySize != 384 {
			diags.AddAttributeError(
				path.Root("key_size"),
				"Invalid MDM ACME issuer key_size",
				"A hardware-bound ECSECPrimeRandom key_size must be 256 or 384, the P-256 or P-384 curve.",
			)
		}
	case keySize != 192 && keySize != 256 && keySize != 384 && keySize != 521:
		diags.AddAttributeError(
			path.Root("key_size"),
			"Invalid MDM ACME issuer key_size",
			"An ECSECPrimeRandom key_size must be 192, 256, 384 or 521, the P-192, P-256, P-384 or P-521 curve.",
		)
	}
}
