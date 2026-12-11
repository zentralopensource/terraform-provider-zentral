package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/zentralopensource/goztl"
)

// Ensure provider defined types fully satisfy framework interfaces
var _ resource.Resource = &TurboOSLogResource{}
var _ resource.ResourceWithImportState = &TurboOSLogResource{}
var _ resource.ResourceWithValidateConfig = &TurboOSLogResource{}

func NewTurboOSLogResource() resource.Resource {
	return &TurboOSLogResource{}
}

// TurboOSLogResource defines the resource implementation.
type TurboOSLogResource struct {
	client *goztl.Client
}

func (r *TurboOSLogResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_turbo_os_log"
}

func (r *TurboOSLogResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages Turbo OS logs. An OS log writes the unified log entries of a machine with log show --style ndjson, and uploads them to Zentral as a zip archive. It runs one time only, when a one-time job schedules it: the Schedule one-time job action on the page of a machine in the Zentral console, or the /api/turbo/one_time_jobs/ endpoint of the API. Zentral refuses it on a zentral_turbo_recurring_job. An OS log managed with Terraform is a recipe, saved to be reused: it has no start and no end, which would go stale, and Terraform sends them as null. A start or an end set in the Zentral console or with the API does not show in a plan, and the next apply of a change removes it. Set a predicate, a last, or both. Requires Zentral v2026.5.32 or later.",
		MarkdownDescription: "The resource `zentral_turbo_os_log` manages Turbo OS logs. An OS log writes the unified log entries of a machine with `log show --style ndjson`, and uploads them to Zentral as a zip archive. It runs one time only, when a one-time job schedules it: the *Schedule one-time job* action on the page of a machine in the Zentral console, or the `/api/turbo/one_time_jobs/` endpoint of the API. Zentral refuses it on a `zentral_turbo_recurring_job`. An OS log managed with Terraform is a recipe, saved to be reused: it has no `start` and no `end`, which would go stale, and Terraform sends them as `null`. A `start` or an `end` set in the Zentral console or with the API does not show in a plan, and the next apply of a change removes it. Set a `predicate`, a `last`, or both. Requires Zentral v2026.5.32 or later.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "ID of the Turbo OS log.",
				MarkdownDescription: "`ID` of the Turbo OS log.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description:         "Name of the Turbo OS log.",
				MarkdownDescription: "Name of the Turbo OS log.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					trimmedStringValidator,
				},
			},
			"description": schema.StringAttribute{
				Description:         "Description of the Turbo OS log.",
				MarkdownDescription: "Description of the Turbo OS log.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Validators: []validator.String{
					trimmedStringValidator,
				},
			},
			"predicate": schema.StringAttribute{
				Description:         "The log show --predicate filter. Zentral does not check it: log show reports a bad predicate in the result of the run.",
				MarkdownDescription: "The `log show --predicate` filter. Zentral does not check it: `log show` reports a bad predicate in the result of the run.",
				Optional:            true,
				Validators: []validator.String{
					characterLengthBetween(1, 2048),
					trimmedStringValidator,
				},
			},
			"last": schema.StringAttribute{
				Description:         "The log show --last duration: a number with an optional s, m, h or d unit, or boot. A number without a unit is a number of seconds. Between 10 seconds and 10 years.",
				MarkdownDescription: "The `log show --last` duration: a number with an optional `s`, `m`, `h` or `d` unit, or `boot`. A number without a unit is a number of seconds. Between 10 seconds and 10 years.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						turboOSLogLastRe,
						"must be a number with an optional s, m, h or d unit, or boot",
					),
				},
			},
			"level": schema.StringAttribute{
				Description:         "The level of the entries: default, info (log show --info) or debug (log show --info --debug). Defaults to default.",
				MarkdownDescription: "The level of the entries: `default`, `info` (`log show --info`) or `debug` (`log show --info --debug`). Defaults to `default`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("default"),
				Validators: []validator.String{
					stringvalidator.OneOf("default", "info", "debug"),
				},
			},
			"max_size": schema.Int64Attribute{
				Description:         "The maximum size of the entries, in bytes, before compression. An archive that stops at max_size is marked truncated. Between 1048576 (1 MiB) and 2147483648 (2 GiB). Defaults to 1073741824 (1 GiB).",
				MarkdownDescription: "The maximum size of the entries, in bytes, before compression. An archive that stops at `max_size` is marked truncated. Between `1048576` (1 MiB) and `2147483648` (2 GiB). Defaults to `1073741824` (1 GiB).",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(1073741824),
				Validators: []validator.Int64{
					int64validator.Between(1048576, 2147483648),
				},
			},
			"version": schema.Int64Attribute{
				Description:         "Version of the Turbo OS log.",
				MarkdownDescription: "Version of the Turbo OS log.",
				Computed:            true,
			},
			"job_id": schema.StringAttribute{
				Description:         "ID of the job this OS log is scheduled with. Use it to schedule the OS log with the Schedule one-time job action on the page of a machine in the Zentral console, or the /api/turbo/one_time_jobs/ endpoint of the API.",
				MarkdownDescription: "`ID` of the job this OS log is scheduled with. Use it to schedule the OS log with the *Schedule one-time job* action on the page of a machine in the Zentral console, or the `/api/turbo/one_time_jobs/` endpoint of the API.",
				Computed:            true,
				// the job outlives the OS log updates. Without this, an update
				// makes job_id unknown, and the jobs referencing it are planned for replacement.
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *TurboOSLogResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data turboOSLog

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	validateTurboOSLog(&resp.Diagnostics, data)
}

func (r *TurboOSLogResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *TurboOSLogResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data turboOSLog

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ztlTOL, _, err := r.client.TurboOSLogs.Create(ctx, turboOSLogRequestWithState(data))
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create Turbo OS log, got error: %s", err),
		)
		return
	}

	tflog.Trace(ctx, "created a Turbo OS log")

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, turboOSLogForState(ztlTOL))...)
}

func (r *TurboOSLogResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data turboOSLog

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ztlTOL, _, err := r.client.TurboOSLogs.GetByID(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Client error",
			fmt.Sprintf("Unable to read Turbo OS log %s, got error: %s", data.ID.ValueString(), err),
		)
		return
	}

	tflog.Trace(ctx, "read a Turbo OS log")

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, turboOSLogForState(ztlTOL))...)
}

func (r *TurboOSLogResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data turboOSLog

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ztlTOL, _, err := r.client.TurboOSLogs.Update(ctx, data.ID.ValueString(), turboOSLogRequestWithState(data))
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update Turbo OS log %s, got error: %s", data.ID.ValueString(), err),
		)
		return
	}

	tflog.Trace(ctx, "updated a Turbo OS log")

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, turboOSLogForState(ztlTOL))...)
}

func (r *TurboOSLogResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data turboOSLog

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.TurboOSLogs.Delete(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete Turbo OS log %s, got error: %s", data.ID.ValueString(), err),
		)
		return
	}

	tflog.Trace(ctx, "deleted a Turbo OS log")
}

func (r *TurboOSLogResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resourceImportStatePassthroughZentralUUID(ctx, "Turbo OS log", req, resp)
}
