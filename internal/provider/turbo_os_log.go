package provider

import (
	"regexp"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/zentralopensource/goztl"
)

// The log show --last syntax, without the forms that Zentral refuses although log show tolerates
// them: a leading + or 0, and boot in another case.
var turboOSLogLastRe = regexp.MustCompile(`^(?:(?P<number>[1-9][0-9]{0,9})(?P<unit>[smhd]?)|boot)$`)

var turboOSLogLastUnitSeconds = map[string]int64{"": 1, "s": 1, "m": 60, "h": 3600, "d": 86400}

const (
	turboOSLogMinDurationSeconds = 10
	turboOSLogMaxDurationSeconds = 3653 * 86400
)

type turboOSLog struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Predicate   types.String `tfsdk:"predicate"`
	Last        types.String `tfsdk:"last"`
	Level       types.String `tfsdk:"level"`
	MaxSize     types.Int64  `tfsdk:"max_size"`
	Version     types.Int64  `tfsdk:"version"`
	JobID       types.String `tfsdk:"job_id"`
}

func turboOSLogForState(tol *goztl.TurboOSLog) turboOSLog {
	return turboOSLog{
		ID:          types.StringValue(tol.ID),
		Name:        types.StringValue(tol.Name),
		Description: types.StringValue(tol.Description),
		Predicate:   optionalStringForState(tol.Predicate),
		Last:        optionalStringForState(tol.Last),
		Level:       types.StringValue(tol.Level),
		MaxSize:     types.Int64Value(tol.MaxSize),
		Version:     types.Int64Value(int64(tol.Version)),
		JobID:       types.StringValue(tol.JobID),
	}
}

func turboOSLogRequestWithState(data turboOSLog) *goztl.TurboOSLogRequest {
	// start and end stay null: a recipe kept in Terraform has no fixed window, which would go stale.
	return &goztl.TurboOSLogRequest{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
		Predicate:   optionalStringWithState(data.Predicate),
		Last:        optionalStringWithState(data.Last),
		Level:       data.Level.ValueString(),
		MaxSize:     data.MaxSize.ValueInt64(),
	}
}

func validateTurboOSLog(diags *diag.Diagnostics, data turboOSLog) {
	if !data.Predicate.IsUnknown() && !data.Last.IsUnknown() && data.Predicate.IsNull() && data.Last.IsNull() {
		diags.AddError(
			"Invalid Turbo OS log",
			"Set a predicate, a last, or both, so that the job does not dump the whole log store.",
		)
	}

	if !data.Last.IsNull() {
		match := turboOSLogLastRe.FindStringSubmatch(data.Last.ValueString())
		if match == nil || match[1] == "" {
			return
		}
		number, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil {
			return
		}
		seconds := number * turboOSLogLastUnitSeconds[match[2]]
		if seconds < turboOSLogMinDurationSeconds || seconds > turboOSLogMaxDurationSeconds {
			diags.AddAttributeError(
				path.Root("last"),
				"Invalid Turbo OS log last",
				"last must be between 10 seconds and 10 years.",
			)
		}
	}
}
