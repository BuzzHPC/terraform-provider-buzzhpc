// Package apps provides resources for the apps.k8smgmt.io API group.
package apps

import (
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	apiVersion = "apps.k8smgmt.io/v3"
	baseURL    = "/apis/apps.k8smgmt.io/v3"
)

func projectPath(project, collection string) string {
	return fmt.Sprintf("%s/projects/%s/%s", baseURL, project, collection)
}

// NewWorkloadResource creates a buzzhpc_workload resource.
func NewWorkloadResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_workload",
		Description: "Manages a BuzzHPC workload (application deployment).",
		APIVersion:  apiVersion,
		Kind:        "Workload",
		CollectionPath: func(project string) string {
			return projectPath(project, "workloads")
		},
		ProjectScoped: true,
	})()
}

// NewWorkloadTemplateResource creates a buzzhpc_workload_template resource.
func NewWorkloadTemplateResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_workload_template",
		Description: "Manages a BuzzHPC workload template.",
		APIVersion:  apiVersion,
		Kind:        "WorkloadTemplate",
		CollectionPath: func(project string) string {
			return projectPath(project, "workloadtemplates")
		},
		ProjectScoped: true,
	})()
}

// NewCatalogResource creates a buzzhpc_catalog resource.
func NewCatalogResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_catalog",
		Description: "Manages a BuzzHPC application catalog.",
		APIVersion:  apiVersion,
		Kind:        "Catalog",
		CollectionPath: func(project string) string {
			return projectPath(project, "catalogs")
		},
		ProjectScoped: true,
	})()
}

// NewOverrideResource creates a buzzhpc_apps_override resource.
func NewOverrideResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_apps_override",
		Description: "Manages a BuzzHPC application override.",
		APIVersion:  apiVersion,
		Kind:        "Override",
		CollectionPath: func(project string) string {
			return projectPath(project, "overrides")
		},
		ProjectScoped: true,
	})()
}
