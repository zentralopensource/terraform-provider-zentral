package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestACMEIssuerDefaultKeySize(t *testing.T) {
	for keyType, want := range map[string]int64{"ECSECPrimeRandom": 384, "RSA": 2048} {
		if got := acmeIssuerDefaultKeySize(keyType); got != want {
			t.Errorf("%s: got %d, want %d", keyType, got, want)
		}
	}
}

func TestValidateMDMACMEIssuerKey(t *testing.T) {
	ec := types.StringValue("ECSECPrimeRandom")
	rsa := types.StringValue("RSA")
	unset := types.Int64Null()
	size := types.Int64Value
	null := types.BoolNull()
	yes := types.BoolValue(true)
	no := types.BoolValue(false)
	unknown := types.BoolUnknown()
	tests := []struct {
		name          string
		keyType       types.String
		keySize       types.Int64
		hardwareBound types.Bool
		attest        types.Bool
		wantError     string
	}{
		// the defaults always pass
		{"EC defaults", ec, unset, null, null, ""},
		{"RSA defaults", rsa, unset, null, null, ""},
		{"EC not hardware bound, attest unset", ec, unset, no, null, ""},
		{"EC not attested", ec, unset, null, no, ""},
		{"RSA hardware_bound false, attest unset", rsa, unset, no, null, ""},
		{"RSA attest false, hardware_bound unset", rsa, unset, null, no, ""},
		// key_size
		{"EC hardware bound P-256", ec, size(256), null, null, ""},
		{"EC hardware bound P-521", ec, size(521), null, null, "Invalid MDM ACME issuer key_size at key_size"},
		{"EC software P-521", ec, size(521), no, null, ""},
		{"EC software P-192", ec, size(192), no, no, ""},
		{"EC software 512", ec, size(512), no, null, "Invalid MDM ACME issuer key_size at key_size"},
		{"EC unknown hardware_bound P-521", ec, size(521), unknown, no, ""},
		{"EC unknown hardware_bound 512", ec, size(512), unknown, no, "Invalid MDM ACME issuer key_size at key_size"},
		{"RSA 4096", rsa, size(4096), null, null, ""},
		{"RSA 1024", rsa, size(1024), null, null, ""},
		{"RSA 1020", rsa, size(1020), null, null, "Invalid MDM ACME issuer key_size at key_size"},
		{"RSA 2049", rsa, size(2049), null, null, "Invalid MDM ACME issuer key_size at key_size"},
		{"RSA 8192", rsa, size(8192), null, null, "Invalid MDM ACME issuer key_size at key_size"},
		// written values that conflict
		{"EC attested, not hardware bound", ec, unset, no, yes, "Invalid MDM ACME issuer attest at attest"},
		{"RSA attested", rsa, unset, null, yes, "Invalid MDM ACME issuer attest at attest"},
		{"RSA attested, not hardware bound", rsa, unset, no, yes, "Invalid MDM ACME issuer attest at attest"},
		{"RSA hardware bound", rsa, unset, yes, null, "Invalid MDM ACME issuer hardware_bound at hardware_bound"},
		{"RSA hardware bound and attested", rsa, unset, yes, yes, "Invalid MDM ACME issuer hardware_bound at hardware_bound"},
		// unknown values are left to the API
		{"unknown key_type", types.StringUnknown(), size(512), yes, yes, ""},
		{"unknown key_size", rsa, types.Int64Unknown(), null, null, ""},
		{"unknown attest", rsa, unset, no, unknown, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateMDMACMEIssuerKey(&diags, mdmACMEIssuer{
				KeyType:       tt.keyType,
				KeySize:       tt.keySize,
				HardwareBound: tt.hardwareBound,
				Attest:        tt.attest,
			})
			var got []string
			for _, d := range diags.Errors() {
				if d, ok := d.(diag.DiagnosticWithPath); ok {
					got = append(got, d.Summary()+" at "+d.Path().String())
				}
			}
			if tt.wantError == "" {
				if diags.HasError() {
					t.Fatalf("unexpected errors: %v", diags)
				}
				return
			}
			if len(got) != 1 || got[0] != tt.wantError {
				t.Fatalf("got %v, want %q", got, tt.wantError)
			}
		})
	}
}
