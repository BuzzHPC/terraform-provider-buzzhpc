package provider

import (
	"context"
	"os"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/client"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources/apps"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources/eaas"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources/gitops"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources/infra"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources/integrations"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources/ncp"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources/opa"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources/paas"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources/security"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources/servicemesh"
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources/system"
	infra_ds "github.com/buzzhpc/terraform-provider-buzzhpc/internal/datasources/infra"
	system_ds "github.com/buzzhpc/terraform-provider-buzzhpc/internal/datasources/system"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const defaultBaseURL = "https://console.buzzhpc.ai"

// Ensure BuzzHPCProvider satisfies the provider.Provider interface.
var _ provider.Provider = &BuzzHPCProvider{}

// BuzzHPCProvider is the top-level Terraform provider.
type BuzzHPCProvider struct {
	version string
}

// BuzzHPCProviderModel describes the provider configuration.
type BuzzHPCProviderModel struct {
	APIKey         types.String `tfsdk:"api_key"`
	BaseURL        types.String `tfsdk:"base_url"`
	DefaultProject types.String `tfsdk:"default_project"`
}

// New returns a provider factory function.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &BuzzHPCProvider{version: version}
	}
}

func (p *BuzzHPCProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "buzzhpc"
	resp.Version = p.version
}

func (p *BuzzHPCProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The BuzzHPC provider manages infrastructure on the buzzhpc.ai Kubernetes Operations platform.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Description: "API key for authenticating with the BuzzHPC API. " +
					"Can also be set via the BUZZHPC_API_KEY environment variable.",
				Optional:  true,
				Sensitive: true,
			},
			"base_url": schema.StringAttribute{
				Description: "Base URL of the BuzzHPC API. Defaults to https://console.buzzhpc.ai. " +
					"Can also be set via the BUZZHPC_BASE_URL environment variable.",
				Optional: true,
			},
			"default_project": schema.StringAttribute{
				Description: "Default project name to use for project-scoped resources when the " +
					"`project` attribute is not explicitly set. " +
					"Can also be set via the BUZZHPC_DEFAULT_PROJECT environment variable.",
				Optional: true,
			},
		},
	}
}

func (p *BuzzHPCProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config BuzzHPCProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := os.Getenv("BUZZHPC_API_KEY")
	if !config.APIKey.IsNull() && !config.APIKey.IsUnknown() {
		apiKey = config.APIKey.ValueString()
	}
	if apiKey == "" {
		resp.Diagnostics.AddError(
			"Missing API Key",
			"The BuzzHPC provider requires an API key. Set it in the provider configuration "+
				"or via the BUZZHPC_API_KEY environment variable.",
		)
		return
	}

	baseURL := os.Getenv("BUZZHPC_BASE_URL")
	if !config.BaseURL.IsNull() && !config.BaseURL.IsUnknown() {
		baseURL = config.BaseURL.ValueString()
	}
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	defaultProject := os.Getenv("BUZZHPC_DEFAULT_PROJECT")
	if !config.DefaultProject.IsNull() && !config.DefaultProject.IsUnknown() {
		defaultProject = config.DefaultProject.ValueString()
	}

	pd := &client.ProviderData{
		Client:         client.New(baseURL, apiKey),
		DefaultProject: defaultProject,
	}

	resp.DataSourceData = pd
	resp.ResourceData = pd
}

func (p *BuzzHPCProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		// system.k8smgmt.io
		system.NewOrganizationResource,
		system.NewProjectResource,
		system.NewPartnerResource,
		system.NewRoleResource,
		system.NewCustomRoleResource,
		// infra.k8smgmt.io
		infra.NewClusterResource,
		infra.NewNamespaceResource,
		infra.NewBlueprintResource,
		infra.NewCredentialResource,
		infra.NewAddonResource,
		infra.NewAddonOverrideResource,
		infra.NewGatewayResource,
		infra.NewFleetPlanResource,
		infra.NewBaremetalMachineResource,
		// apps.k8smgmt.io
		apps.NewWorkloadResource,
		apps.NewWorkloadTemplateResource,
		apps.NewCatalogResource,
		apps.NewOverrideResource,
		// gitops.k8smgmt.io
		gitops.NewAgentResource,
		gitops.NewInfraProvisionerResource,
		gitops.NewPipelineResource,
		gitops.NewSecretGroupResource,
		// eaas.envmgmt.io
		eaas.NewEnvironmentResource,
		eaas.NewEnvironmentTemplateResource,
		eaas.NewResourceTemplateResource,
		eaas.NewDriverResource,
		eaas.NewConfigContextResource,
		eaas.NewWorkflowHandlerResource,
		// paas.envmgmt.io
		paas.NewComputeProfileResource,
		paas.NewComputeInstanceResource,
		paas.NewServiceProfileResource,
		paas.NewServiceResource,
		paas.NewWorkspaceResource,
		// integrations.k8smgmt.io
		integrations.NewRepositoryResource,
		integrations.NewContainerRegistryResource,
		integrations.NewSecretStoreResource,
		integrations.NewSecretProviderClassResource,
		// security.k8smgmt.io
		security.NewClusterNetworkPolicyResource,
		security.NewNamespaceNetworkPolicyResource,
		security.NewNetworkPolicyProfileResource,
		// ncp.envmgmt.io
		ncp.NewVPCResource,
		ncp.NewCIDRResource,
		ncp.NewVlanRangeResource,
		// opa.k8smgmt.io
		opa.NewOPAPolicyResource,
		opa.NewOPAProfileResource,
		opa.NewOPAConstraintResource,
		opa.NewOPAConstraintTemplateResource,
		// servicemesh.k8smgmt.io
		servicemesh.NewMeshProfileResource,
		servicemesh.NewClusterMeshPolicyResource,
		servicemesh.NewNamespaceMeshPolicyResource,
	}
}

func (p *BuzzHPCProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		// system data sources
		system_ds.NewProjectsDataSource,
		system_ds.NewProjectDataSource,
		// infra data sources
		infra_ds.NewClusterDataSource,
		infra_ds.NewClustersDataSource,
		infra_ds.NewNamespaceDataSource,
		infra_ds.NewBlueprintDataSource,
	}
}
