// Package system provides data sources for the system.k8smgmt.io API group.
package system

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/client"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ---------------------------------------------------------------------------
// data.buzzhpc_project — single project lookup
// ---------------------------------------------------------------------------

var _ datasource.DataSource = &ProjectDataSource{}

// ProjectDataSource reads a single project by name.
type ProjectDataSource struct {
	pd *client.ProviderData
}

func NewProjectDataSource() datasource.DataSource { return &ProjectDataSource{} }

func (d *ProjectDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project"
}

func (d *ProjectDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches information about a single BuzzHPC project.",
		Attributes: map[string]schema.Attribute{
			"name":         schema.StringAttribute{Required: true, Description: "Project name."},
			"display_name": schema.StringAttribute{Computed: true},
			"description":  schema.StringAttribute{Computed: true},
			"spec":         schema.StringAttribute{CustomType: jsontypes.NormalizedType{}, Computed: true},
			"status":       schema.StringAttribute{CustomType: jsontypes.NormalizedType{}, Computed: true},
		},
	}
}

type projectDSModel struct {
	Name        types.String         `tfsdk:"name"`
	DisplayName types.String         `tfsdk:"display_name"`
	Description types.String         `tfsdk:"description"`
	Spec        jsontypes.Normalized `tfsdk:"spec"`
	Status      jsontypes.Normalized `tfsdk:"status"`
}

func (d *ProjectDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	pd, ok := resources.ExtractDSProviderData(req.ProviderData, &resp.Diagnostics)
	if ok {
		d.pd = pd
	}
}

func (d *ProjectDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model projectDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var res client.CommonResource
	path := fmt.Sprintf("/apis/system.k8smgmt.io/v3/projects/%s", model.Name.ValueString())
	if err := d.pd.Client.Get(ctx, path, &res); err != nil {
		resp.Diagnostics.AddError("Error reading project", err.Error())
		return
	}

	model.DisplayName = types.StringValue(res.Metadata.DisplayName)
	model.Description = types.StringValue(res.Metadata.Description)
	model.Spec = jsontypes.NewNormalizedValue(specOrEmpty(res.Spec))
	model.Status = jsontypes.NewNormalizedValue(specOrEmpty(res.Status))

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// ---------------------------------------------------------------------------
// data.buzzhpc_projects — list all projects
// ---------------------------------------------------------------------------

var _ datasource.DataSource = &ProjectsDataSource{}

// ProjectsDataSource reads all projects.
type ProjectsDataSource struct {
	pd *client.ProviderData
}

func NewProjectsDataSource() datasource.DataSource { return &ProjectsDataSource{} }

func (d *ProjectsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_projects"
}

type projectItem struct {
	Name        types.String         `tfsdk:"name"`
	DisplayName types.String         `tfsdk:"display_name"`
	Spec        jsontypes.Normalized `tfsdk:"spec"`
}

func (d *ProjectsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all BuzzHPC projects.",
		Attributes: map[string]schema.Attribute{
			"projects": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of projects.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":         schema.StringAttribute{Computed: true},
						"display_name": schema.StringAttribute{Computed: true},
						"spec":         schema.StringAttribute{CustomType: jsontypes.NormalizedType{}, Computed: true},
					},
				},
			},
		},
	}
}

type projectsDSModel struct {
	Projects []projectItem `tfsdk:"projects"`
}

func (d *ProjectsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	pd, ok := resources.ExtractDSProviderData(req.ProviderData, &resp.Diagnostics)
	if ok {
		d.pd = pd
	}
}

func (d *ProjectsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	items, err := d.pd.Client.GetList(ctx, "/apis/system.k8smgmt.io/v3/projects")
	if err != nil {
		resp.Diagnostics.AddError("Error listing projects", err.Error())
		return
	}

	var projects []projectItem
	for _, raw := range items {
		var res client.CommonResource
		if err := json.Unmarshal(raw, &res); err != nil {
			resp.Diagnostics.AddError("Error parsing project", err.Error())
			return
		}
		projects = append(projects, projectItem{
			Name:        types.StringValue(res.Metadata.Name),
			DisplayName: types.StringValue(res.Metadata.DisplayName),
			Spec:        jsontypes.NewNormalizedValue(specOrEmpty(res.Spec)),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &projectsDSModel{Projects: projects})...)
}

func specOrEmpty(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "{}"
	}
	return string(raw)
}
