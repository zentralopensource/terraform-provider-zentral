package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestValidateTurboOSLog(t *testing.T) {
	tests := []struct {
		name      string
		predicate types.String
		last      types.String
		wantError string
	}{
		{"predicate", types.StringValue("process == \"x\""), types.StringNull(), ""},
		{"last", types.StringNull(), types.StringValue("1d"), ""},
		{"predicate and last", types.StringValue("process == \"x\""), types.StringValue("1d"), ""},
		{"last boot", types.StringNull(), types.StringValue("boot"), ""},
		{"no filter", types.StringNull(), types.StringNull(), "Invalid Turbo OS log"},
		{"unknown predicate", types.StringUnknown(), types.StringNull(), ""},
		{"unknown last", types.StringNull(), types.StringUnknown(), ""},
		{"last 10 seconds", types.StringNull(), types.StringValue("10"), ""},
		{"last 9 seconds", types.StringNull(), types.StringValue("9s"), "Invalid Turbo OS log last"},
		{"last 10 years", types.StringNull(), types.StringValue("3653d"), ""},
		{"last over 10 years", types.StringNull(), types.StringValue("3654d"), "Invalid Turbo OS log last"},
		{"last minutes", types.StringNull(), types.StringValue("90m"), ""},
		{"last bad syntax, left to the schema", types.StringNull(), types.StringValue("+5m"), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateTurboOSLog(&diags, turboOSLog{Predicate: tt.predicate, Last: tt.last})
			if tt.wantError == "" {
				if diags.HasError() {
					t.Fatalf("unexpected error: %v", diags)
				}
				return
			}
			if diags.ErrorsCount() != 1 || diags.Errors()[0].Summary() != tt.wantError {
				t.Fatalf("got %v, want one %q error", diags, tt.wantError)
			}
		})
	}
}
