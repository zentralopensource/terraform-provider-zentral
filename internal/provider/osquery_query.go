package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/zentralopensource/goztl"
)

type osqueryQuery struct {
	ID                     types.Int64  `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	SQL                    types.String `tfsdk:"sql"`
	Platforms              types.Set    `tfsdk:"platforms"`
	MinOsqueryVersion      types.String `tfsdk:"minimum_osquery_version"`
	Description            types.String `tfsdk:"description"`
	Value                  types.String `tfsdk:"value"`
	Version                types.Int64  `tfsdk:"version"`
	ComplianceCheckEnabled types.Bool   `tfsdk:"compliance_check_enabled"`
	ComplianceCheckID      types.Int64  `tfsdk:"compliance_check_id"`
	TagID                  types.Int64  `tfsdk:"tag_id"`
	Scheduling             types.Object `tfsdk:"scheduling"`
}

var schedulingAttrTypes = map[string]attr.Type{
	"can_be_denylisted":   types.BoolType,
	"interval":            types.Int64Type,
	"log_removed_actions": types.BoolType,
	"pack_id":             types.Int64Type,
	"shard":               types.Int64Type,
	"snapshot_mode":       types.BoolType,
}

func osqueryQueryForState(oq *goztl.OsqueryQuery) osqueryQuery {
	var scheduling types.Object
	if oq.Scheduling != nil {
		scheduling = types.ObjectValueMust(
			schedulingAttrTypes,
			map[string]attr.Value{
				"can_be_denylisted":   types.BoolValue(oq.Scheduling.CanBeDenyListed),
				"log_removed_actions": types.BoolValue(oq.Scheduling.LogRemovedActions),
				"interval":            types.Int64Value(int64(oq.Scheduling.Interval)),
				"pack_id":             types.Int64Value(int64(oq.Scheduling.PackID)),
				"shard":               optionalInt64ForState(oq.Scheduling.Shard),
				"snapshot_mode":       types.BoolValue(oq.Scheduling.SnapshotMode),
			},
		)
	} else {
		scheduling = types.ObjectNull(schedulingAttrTypes)
	}

	return osqueryQuery{
		ID:                     types.Int64Value(int64(oq.ID)),
		Name:                   types.StringValue(oq.Name),
		SQL:                    types.StringValue(oq.SQL),
		Platforms:              stringSetForState(oq.Platforms),
		MinOsqueryVersion:      optionalStringForState(oq.MinOsqueryVersion),
		Description:            types.StringValue(oq.Description),
		Value:                  types.StringValue(oq.Value),
		Version:                types.Int64Value(int64(oq.Version)),
		ComplianceCheckEnabled: types.BoolValue(oq.ComplianceCheckEnabled),
		ComplianceCheckID:      optionalInt64ForState(oq.ComplianceCheckID),
		TagID:                  optionalInt64ForState(oq.TagID),
		Scheduling:             scheduling,
	}
}

func osqueryQueryRequestWithState(data osqueryQuery) *goztl.OsqueryQueryRequest {
	req := &goztl.OsqueryQueryRequest{
		Name:                   data.Name.ValueString(),
		SQL:                    data.SQL.ValueString(),
		Platforms:              stringListWithStateSet(data.Platforms),
		MinOsqueryVersion:      optionalStringWithState(data.MinOsqueryVersion),
		Description:            data.Description.ValueString(),
		Value:                  data.Value.ValueString(),
		ComplianceCheckEnabled: data.ComplianceCheckEnabled.ValueBool(),
		TagID:                  optionalIntWithState(data.TagID),
	}

	if !data.Scheduling.IsNull() {
		schedulingMap := data.Scheduling.Attributes()
		if schedulingMap != nil {
			schReq := &goztl.OsqueryQuerySchedulingRequest{
				CanBeDenyListed:   schedulingMap["can_be_denylisted"].(types.Bool).ValueBool(),
				LogRemovedActions: schedulingMap["log_removed_actions"].(types.Bool).ValueBool(),
				Interval:          int(schedulingMap["interval"].(types.Int64).ValueInt64()),
				PackID:            int(schedulingMap["pack_id"].(types.Int64).ValueInt64()),
				Shard:             optionalIntWithState(schedulingMap["shard"].(types.Int64)),
				SnapshotMode:      schedulingMap["snapshot_mode"].(types.Bool).ValueBool(),
			}
			req.Scheduling = schReq
		}
	}

	return req
}

// The combinations Zentral refuses, checked in the plan. Unknown values are left to the server.
func validateOsqueryQuery(diags *diag.Diagnostics, data osqueryQuery) {
	isTrue := func(b types.Bool) bool {
		return !b.IsUnknown() && b.ValueBool()
	}
	complianceCheck := isTrue(data.ComplianceCheckEnabled)
	tag := !data.TagID.IsNull() && !data.TagID.IsUnknown()

	if complianceCheck && tag {
		for _, attrName := range []string{"compliance_check_enabled", "tag_id"} {
			diags.AddAttributeError(
				path.Root(attrName),
				"Invalid Attribute Combination",
				"A query can either be a compliance check or a tag update, not both.",
			)
		}
	}

	if complianceCheck && !data.SQL.IsNull() && !data.SQL.IsUnknown() && !strings.Contains(data.SQL.ValueString(), "ztl_status") {
		diags.AddAttributeError(
			path.Root("compliance_check_enabled"),
			"Invalid Attribute Combination",
			"A compliance check query must contain ztl_status in its SQL.",
		)
	}

	if data.Scheduling.IsNull() || data.Scheduling.IsUnknown() {
		return
	}
	schedulingAttrs := data.Scheduling.Attributes()
	snapshotMode, ok := schedulingAttrs["snapshot_mode"].(types.Bool)
	if !ok || snapshotMode.IsUnknown() {
		return
	}
	snapshotModePath := path.Root("scheduling").AtName("snapshot_mode")

	if snapshotMode.ValueBool() {
		if logRemovedActions, ok := schedulingAttrs["log_removed_actions"].(types.Bool); ok && isTrue(logRemovedActions) {
			for _, attrPath := range []path.Path{snapshotModePath, path.Root("scheduling").AtName("log_removed_actions")} {
				diags.AddAttributeError(
					attrPath,
					"Invalid Attribute Combination",
					"log_removed_actions and snapshot_mode are mutually exclusive.",
				)
			}
		}
		return
	}

	if complianceCheck {
		diags.AddAttributeError(
			snapshotModePath,
			"Invalid Attribute Combination",
			"A compliance check query can only be scheduled in snapshot mode.",
		)
	}
	if tag {
		diags.AddAttributeError(
			snapshotModePath,
			"Invalid Attribute Combination",
			"A tag update query can only be scheduled in snapshot mode.",
		)
	}
}

// Removed actions are never logged in snapshot mode, so log_removed_actions left out of the
// configuration follows snapshot_mode instead of a static default.
type osqueryLogRemovedActionsDefault struct{}

func (m osqueryLogRemovedActionsDefault) Description(ctx context.Context) string {
	return "Defaults to the opposite of snapshot_mode."
}

func (m osqueryLogRemovedActionsDefault) MarkdownDescription(ctx context.Context) string {
	return "Defaults to the opposite of `snapshot_mode`."
}

func (m osqueryLogRemovedActionsDefault) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}

	var snapshotMode types.Bool
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, req.Path.ParentPath().AtName("snapshot_mode"), &snapshotMode)...)
	if resp.Diagnostics.HasError() || snapshotMode.IsNull() {
		return
	}
	if snapshotMode.IsUnknown() {
		resp.PlanValue = types.BoolUnknown()
		return
	}
	resp.PlanValue = types.BoolValue(!snapshotMode.ValueBool())
}
