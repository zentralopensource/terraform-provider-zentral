package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/zentralopensource/goztl"
)

// log_removed_actions left out of the configuration follows snapshot_mode.
func TestOsqueryQuerySchedulingPlan(t *testing.T) {
	scheduling := func(snapshotMode types.Bool, logRemovedActions types.Bool, canBeDenylisted types.Bool) types.Object {
		return types.ObjectValueMust(schedulingAttrTypes, map[string]attr.Value{
			"can_be_denylisted":   canBeDenylisted,
			"interval":            types.Int64Value(60),
			"log_removed_actions": logRemovedActions,
			"pack_id":             types.Int64Value(1),
			"shard":               types.Int64Null(),
			"snapshot_mode":       snapshotMode,
		})
	}
	yes := types.BoolValue(true)
	no := types.BoolValue(false)
	unset := types.BoolNull()
	unknown := types.BoolUnknown()
	noBlock := types.ObjectNull(schedulingAttrTypes)
	snapshot := scheduling(yes, no, yes)
	diff := scheduling(no, yes, yes)
	diffNoRemoved := scheduling(no, no, yes)

	tests := []struct {
		name string
		// nil plans a create
		prior  *types.Object
		config types.Object
		want   types.Object
	}{
		{"create, no scheduling", nil, noBlock, noBlock},
		{"update, no scheduling", &noBlock, noBlock, noBlock},
		{"update, scheduling removed", &snapshot, noBlock, noBlock},
		{"create, snapshot", nil, scheduling(yes, unset, unset), snapshot},
		{"create, diff by default", nil, scheduling(unset, unset, unset), diff},
		{"create, diff without removed actions", nil, scheduling(unset, no, unset), diffNoRemoved},
		{"update, scheduling added", &noBlock, scheduling(yes, unset, unset), snapshot},
		{"update, still snapshot", &snapshot, scheduling(yes, unset, unset), snapshot},
		{"update, still diff", &diff, scheduling(unset, unset, unset), diff},
		{"update, snapshot to diff", &snapshot, scheduling(unset, unset, unset), diff},
		{"update, diff to snapshot", &diff, scheduling(yes, unset, unset), snapshot},
		{"update, back to the default", &diffNoRemoved, scheduling(unset, unset, unset), diff},
		{"update, unknown snapshot_mode", &diff, scheduling(unknown, unset, unset), scheduling(unknown, unknown, yes)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := osqueryQueryForState(&goztl.OsqueryQuery{ID: 1, Name: "before", SQL: "SELECT 1;", Version: 1})

			config := state
			config.ID = types.Int64Null()
			config.Version = types.Int64Null()
			config.Name = types.StringValue("after")
			config.Scheduling = tt.config

			var prior *osqueryQuery
			proposed := config
			if tt.prior != nil {
				state.Scheduling = *tt.prior
				prior = &state
				proposed.ID = state.ID
				proposed.Version = state.Version
				proposed.Scheduling = testProposedObject(state.Scheduling, tt.config)
			}

			got := testPlanResource(t, NewOsqueryQueryResource(), prior, config, proposed)
			if !got.Scheduling.Equal(tt.want) {
				t.Fatalf("got %s, want %s", got.Scheduling, tt.want)
			}
		})
	}
}
