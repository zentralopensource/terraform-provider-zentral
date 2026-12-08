package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestACMEIssuerKeySizeDefault(t *testing.T) {
	ctx := context.Background()
	schemaResp := &resource.SchemaResponse{}
	(&MDMACMEIssuerResource{}).Schema(ctx, resource.SchemaRequest{}, schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)

	tests := []struct {
		name    string
		keyType tftypes.Value
		config  types.Int64
		want    types.Int64
	}{
		{"ECSECPrimeRandom", tftypes.NewValue(tftypes.String, "ECSECPrimeRandom"), types.Int64Null(), types.Int64Value(384)},
		{"RSA", tftypes.NewValue(tftypes.String, "RSA"), types.Int64Null(), types.Int64Value(2048)},
		{"set in the configuration", tftypes.NewValue(tftypes.String, "RSA"), types.Int64Value(4096), types.Int64Unknown()},
		{"unknown key_type", tftypes.NewValue(tftypes.String, tftypes.UnknownValue), types.Int64Null(), types.Int64Unknown()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := map[string]tftypes.Value{}
			for name, attributeType := range objectType.AttributeTypes {
				values[name] = tftypes.NewValue(attributeType, nil)
			}
			values["key_type"] = tt.keyType
			req := planmodifier.Int64Request{
				Path:        path.Root("key_size"),
				ConfigValue: tt.config,
				PlanValue:   types.Int64Unknown(),
				Plan:        tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)},
			}
			resp := &planmodifier.Int64Response{PlanValue: req.PlanValue}
			acmeIssuerKeySizeDefault{}.PlanModifyInt64(ctx, req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected error: %v", resp.Diagnostics)
			}
			if !resp.PlanValue.Equal(tt.want) {
				t.Fatalf("got %s, want %s", resp.PlanValue, tt.want)
			}
		})
	}
}

func acmeIssuerTestConfig(t *testing.T, keyType, hardwareBound, attest tftypes.Value) tfsdk.Config {
	t.Helper()
	ctx := context.Background()
	schemaResp := &resource.SchemaResponse{}
	(&MDMACMEIssuerResource{}).Schema(ctx, resource.SchemaRequest{}, schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	values := map[string]tftypes.Value{}
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	values["key_type"] = keyType
	values["hardware_bound"] = hardwareBound
	values["attest"] = attest
	return tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}
}

func TestACMEIssuerFlagDefaults(t *testing.T) {
	ec := tftypes.NewValue(tftypes.String, "ECSECPrimeRandom")
	rsa := tftypes.NewValue(tftypes.String, "RSA")
	unknownKeyType := tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	unset := tftypes.NewValue(tftypes.Bool, nil)
	yes := tftypes.NewValue(tftypes.Bool, true)
	no := tftypes.NewValue(tftypes.Bool, false)
	unknown := tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)

	tests := []struct {
		name              string
		keyType           tftypes.Value
		hardwareBound     tftypes.Value
		attest            tftypes.Value
		wantHardwareBound types.Bool
		wantAttest        types.Bool
	}{
		{"ECSECPrimeRandom", ec, unset, unset, types.BoolValue(true), types.BoolValue(true)},
		{"RSA", rsa, unset, unset, types.BoolValue(false), types.BoolValue(false)},
		{"ECSECPrimeRandom not hardware bound", ec, no, unset, types.BoolUnknown(), types.BoolValue(false)},
		{"ECSECPrimeRandom not attested", ec, unset, no, types.BoolValue(true), types.BoolUnknown()},
		{"RSA hardware bound, refused by the checks", rsa, yes, unset, types.BoolUnknown(), types.BoolValue(true)},
		{"unknown key_type", unknownKeyType, unset, unset, types.BoolUnknown(), types.BoolUnknown()},
		{"unknown hardware_bound", ec, unknown, unset, types.BoolUnknown(), types.BoolUnknown()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			config := acmeIssuerTestConfig(t, tt.keyType, tt.hardwareBound, tt.attest)
			for _, c := range []struct {
				attribute string
				modifier  planmodifier.Bool
				want      types.Bool
			}{
				{"hardware_bound", acmeIssuerHardwareBoundDefault{}, tt.wantHardwareBound},
				{"attest", acmeIssuerAttestDefault{}, tt.wantAttest},
			} {
				var configValue types.Bool
				if diags := config.GetAttribute(ctx, path.Root(c.attribute), &configValue); diags.HasError() {
					t.Fatalf("%s: %v", c.attribute, diags)
				}
				req := planmodifier.BoolRequest{
					Path:        path.Root(c.attribute),
					Config:      config,
					ConfigValue: configValue,
					PlanValue:   types.BoolUnknown(),
				}
				resp := &planmodifier.BoolResponse{PlanValue: req.PlanValue}
				c.modifier.PlanModifyBool(ctx, req, resp)
				if resp.Diagnostics.HasError() {
					t.Fatalf("%s: unexpected error: %v", c.attribute, resp.Diagnostics)
				}
				// A value set in the configuration is left to the framework: the plan value stays as it came.
				if !resp.PlanValue.Equal(c.want) {
					t.Fatalf("%s: got %s, want %s", c.attribute, resp.PlanValue, c.want)
				}
			}
		})
	}
}
