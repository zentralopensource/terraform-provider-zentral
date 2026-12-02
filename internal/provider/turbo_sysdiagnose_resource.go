package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/zentralopensource/goztl"
)

// Ensure provider defined types fully satisfy framework interfaces
var _ resource.Resource = &TurboSysdiagnoseResource{}
var _ resource.ResourceWithImportState = &TurboSysdiagnoseResource{}

func NewTurboSysdiagnoseResource() resource.Resource {
	return &TurboSysdiagnoseResource{}
}

// TurboSysdiagnoseResource defines the resource implementation.
type TurboSysdiagnoseResource struct {
	client *goztl.Client
}

func (r *TurboSysdiagnoseResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_turbo_sysdiagnose"
}

func (r *TurboSysdiagnoseResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages Turbo sysdiagnoses. A sysdiagnose collects a sysdiagnose archive from a machine and uploads it to Zentral. It has no options. It runs one time only, when a one-time job schedules it: the Schedule one-time job action on the page of a machine in the Zentral console, the /api/turbo/one_time_jobs/ endpoint of the API, or a zentral_turbo_one_time_job. Zentral refuses it on a zentral_turbo_recurring_job.",
		MarkdownDescription: "The resource `zentral_turbo_sysdiagnose` manages Turbo sysdiagnoses. A sysdiagnose collects a `sysdiagnose` archive from a machine and uploads it to Zentral. It has no options. It runs one time only, when a one-time job schedules it: the *Schedule one-time job* action on the page of a machine in the Zentral console, the `/api/turbo/one_time_jobs/` endpoint of the API, or a `zentral_turbo_one_time_job`. Zentral refuses it on a `zentral_turbo_recurring_job`.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "ID of the Turbo sysdiagnose.",
				MarkdownDescription: "`ID` of the Turbo sysdiagnose.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description:         "Name of the Turbo sysdiagnose.",
				MarkdownDescription: "Name of the Turbo sysdiagnose.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				Description:         "Description of the Turbo sysdiagnose.",
				MarkdownDescription: "Description of the Turbo sysdiagnose.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"version": schema.Int64Attribute{
				Description:         "Version of the Turbo sysdiagnose.",
				MarkdownDescription: "Version of the Turbo sysdiagnose.",
				Computed:            true,
			},
			"job_id": schema.StringAttribute{
				Description:         "ID of the job this sysdiagnose is scheduled with. Use it to schedule the sysdiagnose with a one-time job.",
				MarkdownDescription: "`ID` of the job this sysdiagnose is scheduled with. Use it to schedule the sysdiagnose with a one-time job.",
				Computed:            true,
				// the job outlives the sysdiagnose updates. Without this, an update
				// makes job_id unknown, and the jobs referencing it are planned for replacement.
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *TurboSysdiagnoseResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *TurboSysdiagnoseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data turboSysdiagnose

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ztlTSD, _, err := r.client.TurboSysdiagnoses.Create(ctx, turboSysdiagnoseRequestWithState(data))
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create Turbo sysdiagnose, got error: %s", err),
		)
		return
	}

	tflog.Trace(ctx, "created a Turbo sysdiagnose")

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, turboSysdiagnoseForState(ztlTSD))...)
}

func (r *TurboSysdiagnoseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data turboSysdiagnose

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ztlTSD, _, err := r.client.TurboSysdiagnoses.GetByID(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Client error",
			fmt.Sprintf("Unable to read Turbo sysdiagnose %s, got error: %s", data.ID.ValueString(), err),
		)
		return
	}

	tflog.Trace(ctx, "read a Turbo sysdiagnose")

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, turboSysdiagnoseForState(ztlTSD))...)
}

func (r *TurboSysdiagnoseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data turboSysdiagnose

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ztlTSD, _, err := r.client.TurboSysdiagnoses.Update(ctx, data.ID.ValueString(), turboSysdiagnoseRequestWithState(data))
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update Turbo sysdiagnose %s, got error: %s", data.ID.ValueString(), err),
		)
		return
	}

	tflog.Trace(ctx, "updated a Turbo sysdiagnose")

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, turboSysdiagnoseForState(ztlTSD))...)
}

func (r *TurboSysdiagnoseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data turboSysdiagnose

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.TurboSysdiagnoses.Delete(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete Turbo sysdiagnose %s, got error: %s", data.ID.ValueString(), err),
		)
		return
	}

	tflog.Trace(ctx, "deleted a Turbo sysdiagnose")
}

func (r *TurboSysdiagnoseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resourceImportStatePassthroughZentralUUID(ctx, "Turbo sysdiagnose", req, resp)
}
