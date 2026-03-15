// Package infra provides data sources for the infra.k8smgmt.io API group.
package infra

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
// data.buzzhpc_cluster
// ---------------------------------------------------------------------------

var _ datasource.DataSource = &ClusterDataSource{}

// ClusterDataSource reads a single cluster.
type ClusterDataSource struct {
	pd *client.ProviderData
}

func NewClusterDataSource() datasource.DataSource { return &ClusterDataSource{} }

func (d *ClusterDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cluster"
}

type clusterDSModel struct {
	Project     types.String         `tfsdk:"project"`
	Name        types.String         `tfsdk:"name"`
	DisplayName types.String         `tfsdk:"display_name"`
	Description types.String         `tfsdk:"description"`
	Spec        jsontypes.Normalized `tfsdk:"spec"`
	Status      jsontypes.Normalized `tfsdk:"status"`
}

func (d *ClusterDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches information about a single BuzzHPC cluster.",
		Attributes: map[string]schema.Attribute{
			"project":      schema.StringAttribute{Required: true, Description: "Project the cluster belongs to."},
			"name":         schema.StringAttribute{Required: true, Description: "Cluster name."},
			"display_name": schema.StringAttribute{Computed: true},
			"description":  schema.StringAttribute{Computed: true},
			"spec":         schema.StringAttribute{CustomType: jsontypes.NormalizedType{}, Computed: true},
			"status":       schema.StringAttribute{CustomType: jsontypes.NormalizedType{}, Computed: true},
		},
	}
}

func (d *ClusterDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	pd, ok := resources.ExtractDSProviderData(req.ProviderData, &resp.Diagnostics)
	if ok {
		d.pd = pd
	}
}

func (d *ClusterDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model clusterDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := fmt.Sprintf("/apis/infra.k8smgmt.io/v3/projects/%s/clusters/%s",
		model.Project.ValueString(), model.Name.ValueString())

	var res client.CommonResource
	if err := d.pd.Client.Get(ctx, path, &res); err != nil {
		resp.Diagnostics.AddError("Error reading cluster", err.Error())
		return
	}

	model.DisplayName = types.StringValue(res.Metadata.DisplayName)
	model.Description = types.StringValue(res.Metadata.Description)
	model.Spec = jsontypes.NewNormalizedValue(specOrEmpty(res.Spec))
	model.Status = jsontypes.NewNormalizedValue(specOrEmpty(res.Status))

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// ---------------------------------------------------------------------------
// data.buzzhpc_clusters
// ---------------------------------------------------------------------------

var _ datasource.DataSource = &ClustersDataSource{}

type ClustersDataSource struct {
	pd *client.ProviderData
}

func NewClustersDataSource() datasource.DataSource { return &ClustersDataSource{} }

func (d *ClustersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_clusters"
}

type clusterItem struct {
	Name        types.String         `tfsdk:"name"`
	DisplayName types.String         `tfsdk:"display_name"`
	Spec        jsontypes.Normalized `tfsdk:"spec"`
	Status      jsontypes.Normalized `tfsdk:"status"`
}

type clustersDSModel struct {
	Project  types.String  `tfsdk:"project"`
	Clusters []clusterItem `tfsdk:"clusters"`
}

func (d *ClustersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all BuzzHPC clusters in a project.",
		Attributes: map[string]schema.Attribute{
			"project": schema.StringAttribute{Required: true, Description: "Project to list clusters from."},
			"clusters": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of clusters.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":         schema.StringAttribute{Computed: true},
						"display_name": schema.StringAttribute{Computed: true},
						"spec":         schema.StringAttribute{CustomType: jsontypes.NormalizedType{}, Computed: true},
						"status":       schema.StringAttribute{CustomType: jsontypes.NormalizedType{}, Computed: true},
					},
				},
			},
		},
	}
}

func (d *ClustersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	pd, ok := resources.ExtractDSProviderData(req.ProviderData, &resp.Diagnostics)
	if ok {
		d.pd = pd
	}
}

func (d *ClustersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model clustersDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := fmt.Sprintf("/apis/infra.k8smgmt.io/v3/projects/%s/clusters", model.Project.ValueString())
	items, err := d.pd.Client.GetList(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError("Error listing clusters", err.Error())
		return
	}

	var clusters []clusterItem
	for _, raw := range items {
		var res client.CommonResource
		if err := json.Unmarshal(raw, &res); err != nil {
			resp.Diagnostics.AddError("Error parsing cluster", err.Error())
			return
		}
		clusters = append(clusters, clusterItem{
			Name:        types.StringValue(res.Metadata.Name),
			DisplayName: types.StringValue(res.Metadata.DisplayName),
			Spec:        jsontypes.NewNormalizedValue(specOrEmpty(res.Spec)),
			Status:      jsontypes.NewNormalizedValue(specOrEmpty(res.Status)),
		})
	}

	model.Clusters = clusters
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// ---------------------------------------------------------------------------
// data.buzzhpc_namespace
// ---------------------------------------------------------------------------

var _ datasource.DataSource = &NamespaceDataSource{}

type NamespaceDataSource struct {
	pd *client.ProviderData
}

func NewNamespaceDataSource() datasource.DataSource { return &NamespaceDataSource{} }

func (d *NamespaceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_namespace"
}

type namespaceDSModel struct {
	Project     types.String         `tfsdk:"project"`
	Name        types.String         `tfsdk:"name"`
	DisplayName types.String         `tfsdk:"display_name"`
	Spec        jsontypes.Normalized `tfsdk:"spec"`
	Status      jsontypes.Normalized `tfsdk:"status"`
}

func (d *NamespaceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches information about a single BuzzHPC namespace.",
		Attributes: map[string]schema.Attribute{
			"project":      schema.StringAttribute{Required: true},
			"name":         schema.StringAttribute{Required: true},
			"display_name": schema.StringAttribute{Computed: true},
			"spec":         schema.StringAttribute{CustomType: jsontypes.NormalizedType{}, Computed: true},
			"status":       schema.StringAttribute{CustomType: jsontypes.NormalizedType{}, Computed: true},
		},
	}
}

func (d *NamespaceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	pd, ok := resources.ExtractDSProviderData(req.ProviderData, &resp.Diagnostics)
	if ok {
		d.pd = pd
	}
}

func (d *NamespaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model namespaceDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := fmt.Sprintf("/apis/infra.k8smgmt.io/v3/projects/%s/namespaces/%s",
		model.Project.ValueString(), model.Name.ValueString())

	var res client.CommonResource
	if err := d.pd.Client.Get(ctx, path, &res); err != nil {
		resp.Diagnostics.AddError("Error reading namespace", err.Error())
		return
	}

	model.DisplayName = types.StringValue(res.Metadata.DisplayName)
	model.Spec = jsontypes.NewNormalizedValue(specOrEmpty(res.Spec))
	model.Status = jsontypes.NewNormalizedValue(specOrEmpty(res.Status))

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// ---------------------------------------------------------------------------
// data.buzzhpc_blueprint
// ---------------------------------------------------------------------------

var _ datasource.DataSource = &BlueprintDataSource{}

type BlueprintDataSource struct {
	pd *client.ProviderData
}

func NewBlueprintDataSource() datasource.DataSource { return &BlueprintDataSource{} }

func (d *BlueprintDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_blueprint"
}

type blueprintDSModel struct {
	Project     types.String         `tfsdk:"project"`
	Name        types.String         `tfsdk:"name"`
	DisplayName types.String         `tfsdk:"display_name"`
	Spec        jsontypes.Normalized `tfsdk:"spec"`
}

func (d *BlueprintDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches information about a single BuzzHPC blueprint.",
		Attributes: map[string]schema.Attribute{
			"project":      schema.StringAttribute{Required: true},
			"name":         schema.StringAttribute{Required: true},
			"display_name": schema.StringAttribute{Computed: true},
			"spec":         schema.StringAttribute{CustomType: jsontypes.NormalizedType{}, Computed: true},
		},
	}
}

func (d *BlueprintDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	pd, ok := resources.ExtractDSProviderData(req.ProviderData, &resp.Diagnostics)
	if ok {
		d.pd = pd
	}
}

func (d *BlueprintDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model blueprintDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := fmt.Sprintf("/apis/infra.k8smgmt.io/v3/projects/%s/blueprints/%s",
		model.Project.ValueString(), model.Name.ValueString())

	var res client.CommonResource
	if err := d.pd.Client.Get(ctx, path, &res); err != nil {
		resp.Diagnostics.AddError("Error reading blueprint", err.Error())
		return
	}

	model.DisplayName = types.StringValue(res.Metadata.DisplayName)
	model.Spec = jsontypes.NewNormalizedValue(specOrEmpty(res.Spec))

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func specOrEmpty(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "{}"
	}
	return string(raw)
}
