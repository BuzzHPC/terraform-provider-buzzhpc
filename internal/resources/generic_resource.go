package resources

import (
	"context"
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/client"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ResourceDef describes a BuzzHPC resource for use with GenericResource.
type ResourceDef struct {
	// TypeName is the Terraform type name, e.g. "buzzhpc_cluster"
	TypeName string
	// Description is the resource description shown in docs.
	Description string
	// APIVersion e.g. "infra.k8smgmt.io/v3"
	APIVersion string
	// Kind e.g. "Cluster"
	Kind string
	// CollectionPath returns the API path to the collection.
	// For project-scoped: "/apis/infra.k8smgmt.io/v3/projects/{project}/clusters"
	CollectionPath func(project string) string
	// ProjectScoped indicates whether the resource requires a project.
	ProjectScoped bool
	// ExtraSchema allows resources to add additional schema attributes.
	ExtraSchema map[string]schema.Attribute
}

// GenericResource is a Terraform resource backed by the BuzzHPC standard CRUD API.
type GenericResource struct {
	rd ResourceDef
	pd *client.ProviderData
}

// NewGenericResource creates a new GenericResource constructor for a given ResourceDef.
func NewGenericResource(rd ResourceDef) func() resource.Resource {
	return func() resource.Resource {
		return &GenericResource{rd: rd}
	}
}

func (r *GenericResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = r.rd.TypeName
}

func (r *GenericResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := CommonSchema(r.rd.ProjectScoped)
	for k, v := range r.rd.ExtraSchema {
		attrs[k] = v
	}
	resp.Schema = schema.Schema{
		Description: r.rd.Description,
		Attributes:  attrs,
	}
}

func (r *GenericResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	pd, ok := ExtractProviderData(req, resp)
	if !ok {
		return
	}
	r.pd = pd
}

func (r *GenericResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var model ResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.resolveProject(&model)

	res, diags := ModelToResource(&model, r.rd.APIVersion, r.rd.Kind)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := r.rd.CollectionPath(model.Project.ValueString())
	if err := r.pd.Client.Post(ctx, path, res, nil, true); err != nil {
		resp.Diagnostics.AddError("Error creating "+r.rd.TypeName, err.Error())
		return
	}

	// Always GET after POST — the API enriches the spec with server-side defaults
	// and may not echo back all metadata fields in the POST response.
	out, d := r.readFromAPI(ctx, model.Project.ValueString(), model.Name.ValueString(), &model)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, out)...)
}

func (r *GenericResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var model ResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	project, name, err := r.parseID(model.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource ID", err.Error())
		return
	}

	path := r.rd.CollectionPath(project) + "/" + name
	var res client.CommonResource
	if err := r.pd.Client.Get(ctx, path, &res); err != nil {
		if HandleNotFound(err, &resp.State, ctx) {
			return
		}
		resp.Diagnostics.AddError("Error reading "+r.rd.TypeName, err.Error())
		return
	}

	out, diags := ResourceToModel(ctx, &res, func() string {
		return r.buildID(res.Metadata.Project, res.Metadata.Name)
	})
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Preserve state values that the API does not echo back faithfully.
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
	// Keep the user's spec in state — the server enriches it with defaults.
	if !model.Spec.IsNull() && !model.Spec.IsUnknown() {
		out.Spec = model.Spec
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, out)...)
}

func (r *GenericResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var model ResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.resolveProject(&model)

	res, diags := ModelToResource(&model, r.rd.APIVersion, r.rd.Kind)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := r.rd.CollectionPath(model.Project.ValueString())
	// fail-on-exists=false → upsert semantics
	if err := r.pd.Client.Post(ctx, path, res, nil, false); err != nil {
		resp.Diagnostics.AddError("Error updating "+r.rd.TypeName, err.Error())
		return
	}

	// GET after POST to read true server state.
	out, d := r.readFromAPI(ctx, model.Project.ValueString(), model.Name.ValueString(), &model)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, out)...)
}

func (r *GenericResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var model ResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	project, name, err := r.parseID(model.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource ID", err.Error())
		return
	}

	path := r.rd.CollectionPath(project) + "/" + name
	if err := r.pd.Client.Delete(ctx, path); err != nil {
		resp.Diagnostics.AddError("Error deleting "+r.rd.TypeName, err.Error())
	}
}

func (r *GenericResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if r.rd.ProjectScoped {
		project, name, err := util.ParseProjectScopedID(req.ID)
		if err != nil {
			resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf(
				"Expected format <project>/<name>, got %q: %s", req.ID, err))
			return
		}
		// Seed state so Read can reconstruct the full object.
		model := ResourceModel{
			ID:      types.StringValue(req.ID),
			Project: types.StringValue(project),
			Name:    types.StringValue(name),
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
	} else {
		model := ResourceModel{
			ID:   types.StringValue(req.ID),
			Name: types.StringValue(req.ID),
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
	}
}

// resolveProject fills in the project from the provider default if not set.
func (r *GenericResource) resolveProject(model *ResourceModel) {
	if r.rd.ProjectScoped && model.Project.IsNull() || model.Project.ValueString() == "" {
		if r.pd != nil && r.pd.DefaultProject != "" {
			model.Project = types.StringValue(r.pd.DefaultProject)
		}
	}
}

func (r *GenericResource) buildID(project, name string) string {
	if r.rd.ProjectScoped && project != "" {
		return util.BuildProjectScopedID(project, name)
	}
	return name
}

func (r *GenericResource) parseID(id string) (project, name string, err error) {
	if r.rd.ProjectScoped {
		return util.ParseProjectScopedID(id)
	}
	return "", id, nil
}

// readFromAPI fetches the current server state and merges it with the plan
// model so that user-managed fields (labels, annotations, display_name) that
// the API may not echo back are preserved from the plan rather than replaced
// with empty values.
func (r *GenericResource) readFromAPI(ctx context.Context, project, name string, plan *ResourceModel) (*ResourceModel, diag.Diagnostics) {
	path := r.rd.CollectionPath(project) + "/" + name
	var res client.CommonResource
	if err := r.pd.Client.Get(ctx, path, &res); err != nil {
		var d diag.Diagnostics
		d.AddError("Error reading "+r.rd.TypeName+" after write", err.Error())
		return nil, d
	}

	out, diags := ResourceToModel(ctx, &res, func() string {
		return r.buildID(res.Metadata.Project, res.Metadata.Name)
	})
	if diags.HasError() {
		return nil, diags
	}

	// If the API returns empty labels/annotations but the plan had null
	// (user never set them), keep null so Terraform doesn't see a diff.
	if plan.Labels.IsNull() && len(res.Metadata.Labels) == 0 {
		out.Labels = types.MapNull(types.StringType)
	}
	if plan.Annotations.IsNull() && len(res.Metadata.Annotations) == 0 {
		out.Annotations = types.MapNull(types.StringType)
	}

	// Preserve display_name/description: use plan value if set, null if plan was null and API returns empty.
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

	// The server enriches spec with defaults. Store the user's configured spec
	// in state (not the server-enriched version) so Terraform doesn't see a
	// perpetual diff. The server's full spec is readable via the status field.
	if !plan.Spec.IsNull() && !plan.Spec.IsUnknown() {
		out.Spec = plan.Spec
	}

	return out, diags
}
