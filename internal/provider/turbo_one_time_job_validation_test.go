package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestValidateTurboOneTimeJob(t *testing.T) {
	tests := []struct {
		name      string
		notBefore types.String
		notAfter  types.String
		wantError bool
	}{
		{"none", types.StringNull(), types.StringNull(), false},
		{"not_before only", types.StringValue("2026-09-01T09:00:00"), types.StringNull(), false},
		{"not_after only", types.StringNull(), types.StringValue("2026-09-01T09:00:00"), false},
		{"same time", types.StringValue("2026-09-01T09:00:00"), types.StringValue("2026-09-01T09:00:00"), false},
		{"after", types.StringValue("2026-09-01T09:00:00"), types.StringValue("2026-09-01T09:00:01"), false},
		{"before", types.StringValue("2026-09-01T09:00:00"), types.StringValue("2026-09-01T08:59:59"), true},
		{"unknown not_after", types.StringValue("2026-09-01T09:00:00"), types.StringUnknown(), false},
		{"year 0 not_before, left to the schema", types.StringValue("0000-01-01T00:00:00"), types.StringValue("2026-01-01T09:00:00"), false},
		{"impossible not_before, left to the schema", types.StringValue("2026-02-30T09:00:00"), types.StringValue("2026-01-01T09:00:00"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateTurboOneTimeJob(&diags, turboOneTimeJob{NotBefore: tt.notBefore, NotAfter: tt.notAfter})
			if !tt.wantError {
				if diags.HasError() {
					t.Fatalf("unexpected error: %v", diags)
				}
				return
			}
			if diags.ErrorsCount() != 1 || diags.Errors()[0].Summary() != "Invalid Turbo one-time job not_after" {
				t.Fatalf("got %v, want one not_after error", diags)
			}
		})
	}
}
