package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// testPlanResource returns the values the provider plans, without a Zentral server. The state after
// apply does not show them: an attribute left unknown in the plan is a change that nobody made, and
// makes what references it unknown. A nil prior plans a create. proposed is the configuration, with the
// prior values of the computed attributes it leaves out, as Terraform sends it.
func testPlanResource[T any](t *testing.T, r resource.Resource, prior *T, config T, proposed T) T {
	t.Helper()
	ctx := context.Background()

	metadataResp := &resource.MetadataResponse{}
	r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "zentral"}, metadataResp)
	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(ctx)

	dynamicValue := func(model *T) *tfprotov6.DynamicValue {
		data := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}
		if model != nil {
			if diags := data.Set(ctx, model); diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}
		}
		value, err := tfprotov6.NewDynamicValue(objectType, data.Raw)
		if err != nil {
			t.Fatal(err)
		}
		return &value
	}

	server, err := testAccProtoV6ProviderFactories["zentral"]()
	if err != nil {
		t.Fatal(err)
	}
	resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         metadataResp.TypeName,
		PriorState:       dynamicValue(prior),
		Config:           dynamicValue(&config),
		ProposedNewState: dynamicValue(&proposed),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		t.Fatalf("unexpected diagnostic: %s: %s", d.Summary, d.Detail)
	}
	raw, err := resp.PlannedState.Unmarshal(objectType)
	if err != nil {
		t.Fatal(err)
	}
	var planned T
	if diags := (tfsdk.Plan{Schema: schemaResp.Schema, Raw: raw}).Get(ctx, &planned); diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	return planned
}

// testProposedObject fills the attributes that the configuration of a nested object leaves out with
// their prior values. Only for objects whose left out attributes are all computed.
func testProposedObject(prior types.Object, config types.Object) types.Object {
	if prior.IsNull() || config.IsNull() {
		return config
	}
	attributes := config.Attributes()
	for name, value := range attributes {
		if value.IsNull() {
			attributes[name] = prior.Attributes()[name]
		}
	}
	return types.ObjectValueMust(config.AttributeTypes(context.Background()), attributes)
}
