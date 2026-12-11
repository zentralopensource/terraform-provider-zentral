package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNaiveTimestampValidator(t *testing.T) {
	tests := []struct {
		name      string
		value     types.String
		wantError string
	}{
		{"valid", types.StringValue("2026-09-01T09:00:00"), ""},
		{"leap day", types.StringValue("2028-02-29T23:59:59"), ""},
		{"null", types.StringNull(), ""},
		{"unknown", types.StringUnknown(), ""},
		{"timezone suffix", types.StringValue("2026-09-01T09:00:00Z"), "Invalid Attribute Value Match"},
		{"fractional seconds", types.StringValue("2026-09-01T09:00:00.5"), "Invalid Attribute Value Match"},
		{"space separator", types.StringValue("2026-09-01 09:00:00"), "Invalid Attribute Value Match"},
		{"not a leap year", types.StringValue("2026-02-29T09:00:00"), "Invalid Attribute Value"},
		{"day 31 in a 30 day month", types.StringValue("2026-09-31T09:00:00"), "Invalid Attribute Value"},
		{"month 13", types.StringValue("2026-13-01T09:00:00"), "Invalid Attribute Value"},
		{"month 0", types.StringValue("2026-00-01T09:00:00"), "Invalid Attribute Value"},
		{"hour 24", types.StringValue("2026-09-01T24:00:00"), "Invalid Attribute Value"},
		{"minute 60", types.StringValue("2026-09-01T09:60:00"), "Invalid Attribute Value"},
		{"year 0", types.StringValue("0000-01-01T00:00:00"), "Invalid Attribute Value"},
		{"year 1", types.StringValue("0001-01-01T00:00:00"), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validator.StringRequest{Path: path.Root("start"), ConfigValue: tt.value}
			resp := &validator.StringResponse{}
			naiveTimestampValidator.ValidateString(context.Background(), req, resp)
			if tt.wantError == "" {
				if resp.Diagnostics.HasError() {
					t.Fatalf("unexpected error: %v", resp.Diagnostics)
				}
				return
			}
			if resp.Diagnostics.ErrorsCount() != 1 || resp.Diagnostics.Errors()[0].Summary() != tt.wantError {
				t.Fatalf("got %v, want one %q error", resp.Diagnostics, tt.wantError)
			}
		})
	}
}
