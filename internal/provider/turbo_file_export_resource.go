package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/zentralopensource/goztl"
)

// Ensure provider defined types fully satisfy framework interfaces
var _ resource.Resource = &TurboFileExportResource{}
var _ resource.ResourceWithImportState = &TurboFileExportResource{}

func NewTurboFileExportResource() resource.Resource {
	return &TurboFileExportResource{}
}

// TurboFileExportResource defines the resource implementation.
type TurboFileExportResource struct {
	client *goztl.Client
}

func (r *TurboFileExportResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_turbo_file_export"
}

func (r *TurboFileExportResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages Turbo file exports. A file export collects the files that match a list of path patterns, and uploads them to Zentral with a manifest. It runs one time only, when a one-time job schedules it: the Schedule one-time job action on the page of a machine in the Zentral console, the /api/turbo/one_time_jobs/ endpoint of the API, or a zentral_turbo_one_time_job. Zentral refuses it on a zentral_turbo_recurring_job.",
		MarkdownDescription: "The resource `zentral_turbo_file_export` manages Turbo file exports. A file export collects the files that match a list of path patterns, and uploads them to Zentral with a manifest. It runs one time only, when a one-time job schedules it: the *Schedule one-time job* action on the page of a machine in the Zentral console, the `/api/turbo/one_time_jobs/` endpoint of the API, or a `zentral_turbo_one_time_job`. Zentral refuses it on a `zentral_turbo_recurring_job`.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "ID of the Turbo file export.",
				MarkdownDescription: "`ID` of the Turbo file export.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description:         "Name of the Turbo file export.",
				MarkdownDescription: "Name of the Turbo file export.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				Description:         "Description of the Turbo file export.",
				MarkdownDescription: "Description of the Turbo file export.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"patterns": schema.ListAttribute{
				Description:         "The absolute path patterns of the files to collect. The syntax is the fnmatch one: *, ? and [...]. A * stops at a /, so a pattern names one directory level. ** and .. segments are refused.",
				MarkdownDescription: "The absolute path patterns of the files to collect. The syntax is the `fnmatch` one: `*`, `?` and `[...]`. A `*` stops at a `/`, so a pattern names one directory level. `**` and `..` segments are refused.",
				ElementType:         types.StringType,
				Required:            true,
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 32),
					listvalidator.ValueStringsAre(stringvalidator.LengthBetween(1, 1024), trimmedStringValidator),
				},
			},
			"max_size": schema.Int64Attribute{
				Description:         "The maximum total size of the collected files, in bytes, before compression. Between 1048576 (1 MiB) and 524288000 (500 MiB). Defaults to 104857600 (100 MiB).",
				MarkdownDescription: "The maximum total size of the collected files, in bytes, before compression. Between `1048576` (1 MiB) and `524288000` (500 MiB). Defaults to `104857600` (100 MiB).",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(104857600),
				Validators: []validator.Int64{
					int64validator.Between(1048576, 524288000),
				},
			},
			"version": schema.Int64Attribute{
				Description:         "Version of the Turbo file export.",
				MarkdownDescription: "Version of the Turbo file export.",
				Computed:            true,
			},
			"job_id": schema.StringAttribute{
				Description:         "ID of the job this file export is scheduled with. Use it to schedule the file export with a one-time job.",
				MarkdownDescription: "`ID` of the job this file export is scheduled with. Use it to schedule the file export with a one-time job.",
				Computed:            true,
				// the job outlives the file export updates. Without this, an update
				// makes job_id unknown, and the jobs referencing it are planned for replacement.
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *TurboFileExportResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*goztl.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *goztl.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *TurboFileExportResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data turboFileExport

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ztlTFE, _, err := r.client.TurboFileExports.Create(ctx, turboFileExportRequestWithState(data))
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create Turbo file export, got error: %s", err),
		)
		return
	}

	tflog.Trace(ctx, "created a Turbo file export")

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, turboFileExportForState(ztlTFE))...)
}

func (r *TurboFileExportResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data turboFileExport

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ztlTFE, _, err := r.client.TurboFileExports.GetByID(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Client error",
			fmt.Sprintf("Unable to read Turbo file export %s, got error: %s", data.ID.ValueString(), err),
		)
		return
	}

	tflog.Trace(ctx, "read a Turbo file export")

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, turboFileExportForState(ztlTFE))...)
}

func (r *TurboFileExportResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data turboFileExport

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ztlTFE, _, err := r.client.TurboFileExports.Update(ctx, data.ID.ValueString(), turboFileExportRequestWithState(data))
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update Turbo file export %s, got error: %s", data.ID.ValueString(), err),
		)
		return
	}

	tflog.Trace(ctx, "updated a Turbo file export")

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, turboFileExportForState(ztlTFE))...)
}

func (r *TurboFileExportResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data turboFileExport

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.TurboFileExports.Delete(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete Turbo file export %s, got error: %s", data.ID.ValueString(), err),
		)
		return
	}

	tflog.Trace(ctx, "deleted a Turbo file export")
}

func (r *TurboFileExportResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resourceImportStatePassthroughZentralUUID(ctx, "Turbo file export", req, resp)
}
