package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestCharacterLengthBetweenValidator(t *testing.T) {
	tests := []struct {
		name      string
		value     types.String
		wantError bool
	}{
		{"null", types.StringNull(), false},
		{"unknown", types.StringUnknown(), false},
		{"empty", types.StringValue(""), true},
		{"one character", types.StringValue("a"), false},
		{"maximum ASCII", types.StringValue(strings.Repeat("a", 2048)), false},
		{"over the maximum", types.StringValue(strings.Repeat("a", 2049)), true},
		// 2048 characters, 4096 bytes
		{"maximum non-ASCII", types.StringValue(strings.Repeat("é", 2048)), false},
		{"over the maximum non-ASCII", types.StringValue(strings.Repeat("é", 2049)), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validator.StringRequest{Path: path.Root("predicate"), ConfigValue: tt.value}
			resp := &validator.StringResponse{}
			characterLengthBetween(1, 2048).ValidateString(context.Background(), req, resp)
			if resp.Diagnostics.HasError() != tt.wantError {
				t.Fatalf("got %v, want an error: %t", resp.Diagnostics, tt.wantError)
			}
		})
	}
}
