# Terraform Provider for BuzzHPC

Manage infrastructure on the [buzzhpc.ai](https://buzzhpc.ai) Kubernetes Operations platform using Terraform.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.5
- [Go](https://golang.org/doc/install) >= 1.22 (for building from source)

## Using the Provider

```hcl
terraform {
  required_providers {
    buzzhpc = {
      source  = "buzzhpc/buzzhpc"
      version = "~> 0.1"
    }
  }
}

provider "buzzhpc" {
  # Set via BUZZHPC_API_KEY environment variable (recommended)
  api_key = var.buzzhpc_api_key

  # Optional: default project for all project-scoped resources
  default_project = "my-project"
}
```

### Authentication

Obtain your API key from the [BuzzHPC console](https://console.buzzhpc.ai). Set it via:

```bash
export BUZZHPC_API_KEY="your-api-key"
```

Or pass it directly in the provider block (use Terraform variables or a secrets manager to avoid storing it in plain text).

## Resources

| Resource | Description |
|---|---|
| `buzzhpc_project` | Projects that group clusters and other resources |
| `buzzhpc_organization` | Organizations |
| `buzzhpc_partner` | Partner/reseller entities |
| `buzzhpc_role` | RBAC roles |
| `buzzhpc_custom_role` | Custom RBAC roles |
| `buzzhpc_cluster` | Kubernetes clusters (EKS, AKS, GKE, vSphere, imported) |
| `buzzhpc_namespace` | Namespaces within a project |
| `buzzhpc_blueprint` | Cluster configuration blueprints |
| `buzzhpc_credential` | Cloud provider credentials |
| `buzzhpc_addon` | Cluster add-ons |
| `buzzhpc_addon_override` | Add-on overrides |
| `buzzhpc_gateway` | Cluster gateways |
| `buzzhpc_fleet_plan` | Multi-cluster fleet plans |
| `buzzhpc_baremetal_machine` | Bare metal machines |
| `buzzhpc_workload` | Application workloads |
| `buzzhpc_workload_template` | Workload templates |
| `buzzhpc_catalog` | Application catalogs |
| `buzzhpc_apps_override` | Application overrides |
| `buzzhpc_gitops_agent` | GitOps agents |
| `buzzhpc_infra_provisioner` | Infrastructure provisioners |
| `buzzhpc_pipeline` | GitOps pipelines |
| `buzzhpc_secret_group` | Secret groups |
| `buzzhpc_environment` | EaaS environments |
| `buzzhpc_environment_template` | Environment templates |
| `buzzhpc_resource_template` | Resource templates (Terraform/Pulumi/OpenTofu) |
| `buzzhpc_driver` | EaaS drivers |
| `buzzhpc_config_context` | Configuration contexts |
| `buzzhpc_workflow_handler` | Workflow handlers |
| `buzzhpc_compute_profile` | PaaS compute profiles |
| `buzzhpc_compute_instance` | PaaS compute instances |
| `buzzhpc_service_profile` | PaaS service profiles |
| `buzzhpc_workspace` | PaaS workspaces |
| `buzzhpc_repository` | Git/Helm repository integrations |
| `buzzhpc_container_registry` | Container registry integrations |
| `buzzhpc_secret_store` | Secret stores |
| `buzzhpc_secret_provider_class` | Secret provider classes |
| `buzzhpc_cluster_network_policy` | Cluster network policies |
| `buzzhpc_namespace_network_policy` | Namespace network policies |
| `buzzhpc_network_policy_profile` | Network policy profiles |
| `buzzhpc_vpc` | Virtual private clouds |
| `buzzhpc_cidr` | CIDR blocks |
| `buzzhpc_vlan_range` | VLAN ranges |
| `buzzhpc_opa_policy` | OPA policies |
| `buzzhpc_opa_profile` | OPA profiles |
| `buzzhpc_opa_constraint` | OPA constraints |
| `buzzhpc_opa_constraint_template` | OPA constraint templates |
| `buzzhpc_mesh_profile` | Service mesh profiles |
| `buzzhpc_cluster_mesh_policy` | Cluster mesh policies |
| `buzzhpc_namespace_mesh_policy` | Namespace mesh policies |

## Data Sources

| Data Source | Description |
|---|---|
| `data.buzzhpc_project` | Read a single project |
| `data.buzzhpc_projects` | List all projects |
| `data.buzzhpc_cluster` | Read a single cluster |
| `data.buzzhpc_clusters` | List all clusters in a project |
| `data.buzzhpc_namespace` | Read a single namespace |
| `data.buzzhpc_blueprint` | Read a single blueprint |

## The `spec` Attribute

All resources use a JSON-encoded `spec` attribute that maps directly to the BuzzHPC API spec object. Use Terraform's built-in `jsonencode()` function to construct it:

```hcl
resource "buzzhpc_cluster" "example" {
  project = "my-project"
  name    = "my-cluster"

  spec = jsonencode({
    type             = "aws-eks"
    cloudCredentials = "my-aws-creds"
    blueprint = {
      name    = "default-blueprint"
      project = "my-project"
    }
    config = {
      version = "1.30"
      region  = "us-east-1"
      workerNodes = [{
        name         = "default"
        instanceType = "m5.xlarge"
        desiredSize  = 3
        minSize      = 1
        maxSize      = 10
      }]
    }
  })
}
```

The spec structure varies by resource type. Refer to the [BuzzHPC API documentation](https://console.buzzhpc.ai/openapi-explorer) for the full schema for each resource.

## Importing Existing Resources

All project-scoped resources use a `<project>/<name>` composite ID for import:

```bash
terraform import buzzhpc_cluster.example my-project/my-cluster
terraform import buzzhpc_namespace.app my-project/app-namespace
```

Org-scoped resources (projects, organizations, etc.) use just the name:

```bash
terraform import buzzhpc_project.example my-project
```

## Building from Source

```bash
git clone https://github.com/buzzhpc/terraform-provider-buzzhpc
cd terraform-provider-buzzhpc
go build ./...
go install ./...
```

## Running Acceptance Tests

Acceptance tests require a live BuzzHPC account:

```bash
export BUZZHPC_API_KEY="your-api-key"
export TF_ACC=1
go test ./... -v -timeout 120m
```

## Development

```bash
# Run unit tests
make test

# Build
make build

# Generate docs
make docs
```
