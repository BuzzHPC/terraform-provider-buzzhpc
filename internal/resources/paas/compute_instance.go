package paas

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/client"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// computeInstanceModel extends ResourceModel with a workspace field.
type computeInstanceModel struct {
	ID          types.String         `tfsdk:"id"`
	Name        types.String         `tfsdk:"name"`
	Project     types.String         `tfsdk:"project"`
	Workspace   types.String         `tfsdk:"workspace"`
	DisplayName types.String         `tfsdk:"display_name"`
	Description types.String         `tfsdk:"description"`
	Labels      types.Map            `tfsdk:"labels"`
	Annotations types.Map            `tfsdk:"annotations"`
	Spec        jsontypes.Normalized `tfsdk:"spec"`
	Status      jsontypes.Normalized `tfsdk:"status"`
}

// ComputeInstanceResource manages workspace-scoped compute instances.
type ComputeInstanceResource struct {
	pd *client.ProviderData
}

// NewComputeInstanceResource creates a buzzhpc_compute_instance resource.
func NewComputeInstanceResource() resource.Resource {
	return &ComputeInstanceResource{}
}

func (r *ComputeInstanceResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "buzzhpc_compute_instance"
}

func (r *ComputeInstanceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a BuzzHPC PaaS compute instance within a workspace.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Resource identifier (<project>/<workspace>/<name>).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the compute instance.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"project": schema.StringAttribute{
				Required:    true,
				Description: "Project the compute instance belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"workspace": schema.StringAttribute{
				Required:    true,
				Description: "Workspace the compute instance belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"display_name": schema.StringAttribute{Optional: true, Description: "Human-readable display name."},
			"description":  schema.StringAttribute{Optional: true, Description: "Description of the resource."},
			"labels": schema.MapAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Key-value labels attached to the resource. The server may add labels automatically.",
			},
			"annotations": schema.MapAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Key-value annotations attached to the resource.",
			},
			"spec": schema.StringAttribute{
				CustomType:  jsontypes.NormalizedType{},
				Optional:    true,
				Computed:    true,
				Description: "JSON-encoded specification for the compute instance.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				CustomType:  jsontypes.NormalizedType{},
				Computed:    true,
				Description: "JSON-encoded status of the compute instance (read-only).",
			},
		},
	}
}

func (r *ComputeInstanceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	pd, ok := resources.ExtractProviderData(req, resp)
	if !ok {
		return
	}
	r.pd = pd
}

func (r *ComputeInstanceResource) collectionPath(project, workspace string) string {
	return fmt.Sprintf("%s/projects/%s/workspaces/%s/computeinstances", baseURL, project, workspace)
}

func (r *ComputeInstanceResource) buildID(project, workspace, name string) string {
	return fmt.Sprintf("%s/%s/%s", project, workspace, name)
}

func (r *ComputeInstanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var model computeInstanceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if model.Project.IsNull() || model.Project.ValueString() == "" {
		if r.pd != nil && r.pd.DefaultProject != "" {
			model.Project = types.StringValue(r.pd.DefaultProject)
		}
	}

	res, diags := r.modelToResource(&model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := r.collectionPath(model.Project.ValueString(), model.Workspace.ValueString())
	if err := r.pd.Client.Post(ctx, path, res, nil, true); err != nil {
		resp.Diagnostics.AddError("Error creating buzzhpc_compute_instance", err.Error())
		return
	}

	out, d := r.readFromAPI(ctx, model.Project.ValueString(), model.Workspace.ValueString(), model.Name.ValueString(), &model)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, out)...)
}

func (r *ComputeInstanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var model computeInstanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := r.collectionPath(model.Project.ValueString(), model.Workspace.ValueString()) + "/" + model.Name.ValueString()
	var res client.CommonResource
	if err := r.pd.Client.Get(ctx, path, &res); err != nil {
		if resources.HandleNotFound(err, &resp.State, ctx) {
			return
		}
		resp.Diagnostics.AddError("Error reading buzzhpc_compute_instance", err.Error())
		return
	}

	out, diags := r.resourceToModel(ctx, &res, model.Project.ValueString(), model.Workspace.ValueString())
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Preserve state values the API may not echo back
	if model.Labels.IsNull() && len(res.Metadata.Labels) == 0 {
		out.Labels = types.MapNull(types.StringType)
	}
	if model.Annotations.IsNull() && len(res.Metadata.Annotations) == 0 {
		out.Annotations = types.MapNull(types.StringType)
	}
	if res.Metadata.DisplayName == "" {
		if model.DisplayName.IsNull() {
			out.DisplayName = types.StringNull()
		} else {
			out.DisplayName = model.DisplayName
		}
	}
	if res.Metadata.Description == "" {
		if model.Description.IsNull() {
			out.Description = types.StringNull()
		} else {
			out.Description = model.Description
		}
	}
	if !model.Spec.IsNull() && !model.Spec.IsUnknown() {
		out.Spec = model.Spec
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, out)...)
}

func (r *ComputeInstanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var model computeInstanceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, diags := r.modelToResource(&model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := r.collectionPath(model.Project.ValueString(), model.Workspace.ValueString())
	if err := r.pd.Client.Post(ctx, path, res, nil, false); err != nil {
		resp.Diagnostics.AddError("Error updating buzzhpc_compute_instance", err.Error())
		return
	}

	out, d := r.readFromAPI(ctx, model.Project.ValueString(), model.Workspace.ValueString(), model.Name.ValueString(), &model)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, out)...)
}

func (r *ComputeInstanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var model computeInstanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := r.collectionPath(model.Project.ValueString(), model.Workspace.ValueString()) + "/" + model.Name.ValueString()
	if err := r.pd.Client.Delete(ctx, path); err != nil {
		resp.Diagnostics.AddError("Error deleting buzzhpc_compute_instance", err.Error())
	}
}

func (r *ComputeInstanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Expected format: <project>/<workspace>/<name>
	var project, workspace, name string
	if _, err := fmt.Sscanf(req.ID, "%s", &name); err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "Expected format <project>/<workspace>/<name>")
		return
	}
	// Parse manually
	parts := splitThree(req.ID)
	if parts == nil {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected format <project>/<workspace>/<name>, got %q", req.ID))
		return
	}
	project, workspace, name = parts[0], parts[1], parts[2]
	model := computeInstanceModel{
		ID:        types.StringValue(req.ID),
		Project:   types.StringValue(project),
		Workspace: types.StringValue(workspace),
		Name:      types.StringValue(name),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func splitThree(id string) []string {
	var parts []string
	start := 0
	for i, c := range id {
		if c == '/' {
			parts = append(parts, id[start:i])
			start = i + 1
			if len(parts) == 2 {
				parts = append(parts, id[start:])
				return parts
			}
		}
	}
	return nil
}

func (r *ComputeInstanceResource) readFromAPI(ctx context.Context, project, workspace, name string, plan *computeInstanceModel) (*computeInstanceModel, diag.Diagnostics) {
	path := r.collectionPath(project, workspace) + "/" + name
	var res client.CommonResource
	if err := r.pd.Client.Get(ctx, path, &res); err != nil {
		var d diag.Diagnostics
		d.AddError("Error reading buzzhpc_compute_instance after write", err.Error())
		return nil, d
	}

	out, diags := r.resourceToModel(ctx, &res, project, workspace)
	if diags.HasError() {
		return nil, diags
	}

	if plan.Labels.IsNull() && len(res.Metadata.Labels) == 0 {
		out.Labels = types.MapNull(types.StringType)
	}
	if plan.Annotations.IsNull() && len(res.Metadata.Annotations) == 0 {
		out.Annotations = types.MapNull(types.StringType)
	}
	if res.Metadata.DisplayName == "" {
		if plan.DisplayName.IsNull() {
			out.DisplayName = types.StringNull()
		} else {
			out.DisplayName = plan.DisplayName
		}
	}
	if res.Metadata.Description == "" {
		if plan.Description.IsNull() {
			out.Description = types.StringNull()
		} else {
			out.Description = plan.Description
		}
	}
	if !plan.Spec.IsNull() && !plan.Spec.IsUnknown() {
		out.Spec = plan.Spec
	}

	return out, diags
}

func (r *ComputeInstanceResource) modelToResource(model *computeInstanceModel) (*client.CommonResource, diag.Diagnostics) {
	var diags diag.Diagnostics

	labels, d := resources.MapToStringMap(model.Labels)
	diags.Append(d...)
	annotations, d := resources.MapToStringMap(model.Annotations)
	diags.Append(d...)
	if diags.HasError() {
		return nil, diags
	}

	res := &client.CommonResource{
		APIVersion: apiVersion,
		Kind:       "ComputeInstance",
		Metadata: client.Metadata{
			Name:        model.Name.ValueString(),
			Project:     model.Project.ValueString(),
			DisplayName: model.DisplayName.ValueString(),
			Description: model.Description.ValueString(),
			Labels:      labels,
			Annotations: annotations,
		},
	}

	if !model.Spec.IsNull() && !model.Spec.IsUnknown() {
		res.Spec = json.RawMessage(model.Spec.ValueString())
	}

	return res, diags
}

func (r *ComputeInstanceResource) resourceToModel(ctx context.Context, res *client.CommonResource, project, workspace string) (*computeInstanceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	labels, d := resources.StringMapToMap(ctx, res.Metadata.Labels)
	diags.Append(d...)
	annotations, d := resources.StringMapToMap(ctx, res.Metadata.Annotations)
	diags.Append(d...)
	if diags.HasError() {
		return nil, diags
	}

	name := res.Metadata.Name
	model := &computeInstanceModel{
		ID:          types.StringValue(r.buildID(project, workspace, name)),
		Name:        types.StringValue(name),
		Project:     types.StringValue(project),
		Workspace:   types.StringValue(workspace),
		DisplayName: types.StringValue(res.Metadata.DisplayName),
		Description: types.StringValue(res.Metadata.Description),
		Labels:      labels,
		Annotations: annotations,
	}

	if len(res.Spec) > 0 {
		model.Spec = jsontypes.NewNormalizedValue(string(res.Spec))
	} else {
		model.Spec = jsontypes.NewNormalizedValue("{}")
	}

	if len(res.Status) > 0 {
		model.Status = jsontypes.NewNormalizedValue(string(res.Status))
	} else {
		model.Status = jsontypes.NewNormalizedValue("{}")
	}

	return model, diags
}

// Ensure interface compliance.
var _ resource.Resource = &ComputeInstanceResource{}
var _ resource.ResourceWithConfigure = &ComputeInstanceResource{}
var _ resource.ResourceWithImportState = &ComputeInstanceResource{}
