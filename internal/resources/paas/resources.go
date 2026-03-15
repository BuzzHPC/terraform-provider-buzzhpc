// Package paas provides resources for the paas.envmgmt.io API group.
package paas

import (
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	apiVersion = "paas.envmgmt.io/v1"
	baseURL    = "/apis/paas.envmgmt.io/v1"
)

func projectPath(project, collection string) string {
	return fmt.Sprintf("%s/projects/%s/%s", baseURL, project, collection)
}

// NewComputeProfileResource creates a buzzhpc_compute_profile resource.
func NewComputeProfileResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_compute_profile",
		Description: "Manages a BuzzHPC PaaS compute profile defining VM/container compute requirements.",
		APIVersion:  apiVersion,
		Kind:        "ComputeProfile",
		CollectionPath: func(project string) string {
			return projectPath(project, "computeprofiles")
		},
		ProjectScoped: true,
	})()
}

// NewServiceProfileResource creates a buzzhpc_service_profile resource.
func NewServiceProfileResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_service_profile",
		Description: "Manages a BuzzHPC PaaS service profile.",
		APIVersion:  apiVersion,
		Kind:        "ServiceProfile",
		CollectionPath: func(project string) string {
			return projectPath(project, "serviceprofiles")
		},
		ProjectScoped: true,
	})()
}

// NewWorkspaceResource creates a buzzhpc_workspace resource.
func NewWorkspaceResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_workspace",
		Description: "Manages a BuzzHPC PaaS workspace.",
		APIVersion:  apiVersion,
		Kind:        "Workspace",
		CollectionPath: func(project string) string {
			return projectPath(project, "workspaces")
		},
		ProjectScoped: true,
	})()
}
