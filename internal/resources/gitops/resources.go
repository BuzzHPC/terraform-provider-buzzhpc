// Package gitops provides resources for the gitops.k8smgmt.io API group.
package gitops

import (
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	apiVersion = "gitops.k8smgmt.io/v3"
	baseURL    = "/apis/gitops.k8smgmt.io/v3"
)

func projectPath(project, collection string) string {
	return fmt.Sprintf("%s/projects/%s/%s", baseURL, project, collection)
}

// NewAgentResource creates a buzzhpc_gitops_agent resource.
func NewAgentResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_gitops_agent",
		Description: "Manages a BuzzHPC GitOps agent for repository synchronisation.",
		APIVersion:  apiVersion,
		Kind:        "Agent",
		CollectionPath: func(project string) string {
			return projectPath(project, "agents")
		},
		ProjectScoped: true,
	})()
}

// NewInfraProvisionerResource creates a buzzhpc_infra_provisioner resource.
func NewInfraProvisionerResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_infra_provisioner",
		Description: "Manages a BuzzHPC infrastructure provisioner.",
		APIVersion:  apiVersion,
		Kind:        "InfraProvisioner",
		CollectionPath: func(project string) string {
			return projectPath(project, "infraprovisioners")
		},
		ProjectScoped: true,
	})()
}

// NewPipelineResource creates a buzzhpc_pipeline resource.
func NewPipelineResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_pipeline",
		Description: "Manages a BuzzHPC GitOps pipeline.",
		APIVersion:  apiVersion,
		Kind:        "Pipeline",
		CollectionPath: func(project string) string {
			return projectPath(project, "pipelines")
		},
		ProjectScoped: true,
	})()
}

// NewSecretGroupResource creates a buzzhpc_secret_group resource.
func NewSecretGroupResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_secret_group",
		Description: "Manages a BuzzHPC secret group for GitOps.",
		APIVersion:  apiVersion,
		Kind:        "SecretGroup",
		CollectionPath: func(project string) string {
			return projectPath(project, "secretgroups")
		},
		ProjectScoped: true,
	})()
}
