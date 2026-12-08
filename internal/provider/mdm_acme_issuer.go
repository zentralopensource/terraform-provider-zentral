package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/zentralopensource/goztl"
)

const (
	tfACMEIssuerRSAKeyType              string = "RSA"
	tfACMEIssuerECSECPrimeRandomKeyType        = "ECSECPrimeRandom"
	tfACMEIssuerDefaultECKeySize        int64  = 384
	tfACMEIssuerDefaultRSAKeySize       int64  = 2048
	tfACMEIssuerDefaultKeyUsage         int64  = 0
)

type mdmACMEIssuer struct {
	ID               types.String `tfsdk:"id"`
	Name             types.String `tfsdk:"name"`
	Description      types.String `tfsdk:"description"`
	DirectoryURL     types.String `tfsdk:"directory_url"`
	KeyType          types.String `tfsdk:"key_type"`
	KeySize          types.Int64  `tfsdk:"key_size"`
	UsageFlags       types.Int64  `tfsdk:"usage_flags"`
	ExtendedKeyUsage types.Set    `tfsdk:"extended_key_usage"`
	HardwareBound    types.Bool   `tfsdk:"hardware_bound"`
	Attest           types.Bool   `tfsdk:"attest"`
	Backend          types.String `tfsdk:"backend"`
	IDent            types.Object `tfsdk:"ident"`
	MicrosoftCA      types.Object `tfsdk:"microsoft_ca"`
	OktaCA           types.Object `tfsdk:"okta_ca"`
	StaticChallenge  types.Object `tfsdk:"static_challenge"`
}

func mdmACMEIssuerForState(mai *goztl.MDMACMEIssuer) mdmACMEIssuer {
	return mdmACMEIssuer{
		ID:               types.StringValue(mai.ID),
		Name:             types.StringValue(mai.Name),
		Description:      types.StringValue(mai.Description),
		DirectoryURL:     types.StringValue(mai.DirectoryURL),
		KeyType:          types.StringValue(mai.KeyType),
		KeySize:          types.Int64Value(int64(mai.KeySize)),
		UsageFlags:       types.Int64Value(int64(mai.UsageFlags)),
		ExtendedKeyUsage: stringSetForState(mai.ExtendedKeyUsage),
		HardwareBound:    types.BoolValue(mai.HardwareBound),
		Attest:           types.BoolValue(mai.Attest),
		Backend:          optionalStringForState(mai.Backend),
		IDent:            identBackendForState(mai.IDent),
		MicrosoftCA:      microsoftCABackendForState(mai.MicrosoftCA),
		OktaCA:           microsoftCABackendForState(mai.OktaCA),
		StaticChallenge:  staticChallengeBackendForState(mai.StaticChallenge),
	}
}

func mdmACMEIssuerRequestWithState(data mdmACMEIssuer) *goztl.MDMACMEIssuerRequest {
	return &goztl.MDMACMEIssuerRequest{
		Name:             data.Name.ValueString(),
		Description:      data.Description.ValueString(),
		DirectoryURL:     data.DirectoryURL.ValueString(),
		KeyType:          data.KeyType.ValueString(),
		KeySize:          int(data.KeySize.ValueInt64()),
		UsageFlags:       int(data.UsageFlags.ValueInt64()),
		ExtendedKeyUsage: stringListWithStateSet(data.ExtendedKeyUsage),
		HardwareBound:    data.HardwareBound.ValueBool(),
		Attest:           data.Attest.ValueBool(),
		Backend:          data.Backend.ValueString(),
		IDent:            identBackendWithState(data.IDent),
		MicrosoftCA:      microsoftCABackendWithState(data.MicrosoftCA),
		OktaCA:           microsoftCABackendWithState(data.OktaCA),
		StaticChallenge:  staticChallengeBackendWithState(data.StaticChallenge),
	}
}

func acmeIssuerDefaultKeySize(keyType string) int64 {
	if keyType == tfACMEIssuerRSAKeyType {
		return tfACMEIssuerDefaultRSAKeySize
	}
	return tfACMEIssuerDefaultECKeySize
}

// A static default can only fit one key type: 384 is a P-384 curve, and too small for an RSA key.
type acmeIssuerKeySizeDefault struct{}

func (m acmeIssuerKeySizeDefault) Description(ctx context.Context) string {
	return fmt.Sprintf(
		"Defaults to %d for an %s key, and to %d for an %s key.",
		tfACMEIssuerDefaultECKeySize, tfACMEIssuerECSECPrimeRandomKeyType,
		tfACMEIssuerDefaultRSAKeySize, tfACMEIssuerRSAKeyType,
	)
}

func (m acmeIssuerKeySizeDefault) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m acmeIssuerKeySizeDefault) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	if !req.ConfigValue.IsNull() {
		return
	}
	var keyType types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("key_type"), &keyType)...)
	if resp.Diagnostics.HasError() || keyType.IsNull() || keyType.IsUnknown() {
		return
	}
	resp.PlanValue = types.Int64Value(acmeIssuerDefaultKeySize(keyType.ValueString()))
}

// hardware_bound defaults to true for an ECSECPrimeRandom key, and to false for an RSA key, which cannot be
// hardware bound. Unknown when hardware_bound is unset and key_type unknown.
func acmeIssuerHardwareBound(hardwareBound types.Bool, keyType types.String) types.Bool {
	if !hardwareBound.IsNull() {
		return hardwareBound
	}
	if keyType.IsNull() || keyType.IsUnknown() {
		return types.BoolUnknown()
	}
	return types.BoolValue(keyType.ValueString() != tfACMEIssuerRSAKeyType)
}

// attest defaults to hardware_bound: an attested key must be hardware bound, and a hardware-bound key is
// attested unless attest is false.
func acmeIssuerAttest(attest types.Bool, hardwareBound types.Bool, keyType types.String) types.Bool {
	if !attest.IsNull() {
		return attest
	}
	return acmeIssuerHardwareBound(hardwareBound, keyType)
}

func acmeIssuerFlagsConfig(ctx context.Context, config tfsdk.Config) (hardwareBound types.Bool, attest types.Bool, keyType types.String, diags diag.Diagnostics) {
	diags.Append(config.GetAttribute(ctx, path.Root("hardware_bound"), &hardwareBound)...)
	diags.Append(config.GetAttribute(ctx, path.Root("attest"), &attest)...)
	diags.Append(config.GetAttribute(ctx, path.Root("key_type"), &keyType)...)
	return
}

// Static defaults can only fit one key type: true for hardware_bound and attest is refused for an RSA key.
type acmeIssuerHardwareBoundDefault struct{}

func (m acmeIssuerHardwareBoundDefault) Description(ctx context.Context) string {
	return fmt.Sprintf("Defaults to true for an %s key, and to false for an %s key.", tfACMEIssuerECSECPrimeRandomKeyType, tfACMEIssuerRSAKeyType)
}

func (m acmeIssuerHardwareBoundDefault) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m acmeIssuerHardwareBoundDefault) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}
	hardwareBound, _, keyType, diags := acmeIssuerFlagsConfig(ctx, req.Config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if v := acmeIssuerHardwareBound(hardwareBound, keyType); !v.IsUnknown() {
		resp.PlanValue = v
	}
}

type acmeIssuerAttestDefault struct{}

func (m acmeIssuerAttestDefault) Description(ctx context.Context) string {
	return "Defaults to the value of hardware_bound."
}

func (m acmeIssuerAttestDefault) MarkdownDescription(ctx context.Context) string {
	return "Defaults to the value of `hardware_bound`."
}

func (m acmeIssuerAttestDefault) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}
	hardwareBound, attest, keyType, diags := acmeIssuerFlagsConfig(ctx, req.Config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if v := acmeIssuerAttest(attest, hardwareBound, keyType); !v.IsUnknown() {
		resp.PlanValue = v
	}
}
