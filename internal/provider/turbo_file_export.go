package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/zentralopensource/goztl"
)

type turboFileExport struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Patterns    types.List   `tfsdk:"patterns"`
	MaxSize     types.Int64  `tfsdk:"max_size"`
	Version     types.Int64  `tfsdk:"version"`
	JobID       types.String `tfsdk:"job_id"`
}

func turboFileExportForState(tfe *goztl.TurboFileExport) turboFileExport {
	return turboFileExport{
		ID:          types.StringValue(tfe.ID),
		Name:        types.StringValue(tfe.Name),
		Description: types.StringValue(tfe.Description),
		Patterns:    stringListForState(tfe.Patterns),
		MaxSize:     types.Int64Value(int64(tfe.MaxSize)),
		Version:     types.Int64Value(int64(tfe.Version)),
		JobID:       types.StringValue(tfe.JobID),
	}
}

func turboFileExportRequestWithState(data turboFileExport) *goztl.TurboFileExportRequest {
	return &goztl.TurboFileExportRequest{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
		Patterns:    stringListWithStateList(data.Patterns),
		MaxSize:     optionalIntWithState(data.MaxSize),
	}
}
