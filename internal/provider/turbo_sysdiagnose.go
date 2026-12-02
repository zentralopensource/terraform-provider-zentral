package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/zentralopensource/goztl"
)

type turboSysdiagnose struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Version     types.Int64  `tfsdk:"version"`
	JobID       types.String `tfsdk:"job_id"`
}

func turboSysdiagnoseForState(tsd *goztl.TurboSysdiagnose) turboSysdiagnose {
	return turboSysdiagnose{
		ID:          types.StringValue(tsd.ID),
		Name:        types.StringValue(tsd.Name),
		Description: types.StringValue(tsd.Description),
		Version:     types.Int64Value(int64(tsd.Version)),
		JobID:       types.StringValue(tsd.JobID),
	}
}

func turboSysdiagnoseRequestWithState(data turboSysdiagnose) *goztl.TurboSysdiagnoseRequest {
	return &goztl.TurboSysdiagnoseRequest{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
	}
}
