// Package eaas provides resources for the eaas.envmgmt.io API group.
package eaas

import (
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	apiVersion = "eaas.envmgmt.io/v1"
	baseURL    = "/apis/eaas.envmgmt.io/v1"
)

func projectPath(project, collection string) string {
	return fmt.Sprintf("%s/projects/%s/%s", baseURL, project, collection)
}

// NewEnvironmentResource creates a buzzhpc_environment resource.
func NewEnvironmentResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_environment",
		Description: "Manages a BuzzHPC EaaS environment. An environment is a deployable unit composed of resources.",
		APIVersion:  apiVersion,
		Kind:        "Environment",
		CollectionPath: func(project string) string {
			return projectPath(project, "environments")
		},
		ProjectScoped: true,
	})()
}

// NewEnvironmentTemplateResource creates a buzzhpc_environment_template resource.
func NewEnvironmentTemplateResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_environment_template",
		Description: "Manages a BuzzHPC environment template used to stamp out environments.",
		APIVersion:  apiVersion,
		Kind:        "EnvironmentTemplate",
		CollectionPath: func(project string) string {
			return projectPath(project, "environmenttemplates")
		},
		ProjectScoped: true,
	})()
}

// NewResourceTemplateResource creates a buzzhpc_resource_template resource.
func NewResourceTemplateResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_resource_template",
		Description: "Manages a BuzzHPC resource template (Terraform/Pulumi/OpenTofu module wrapper).",
		APIVersion:  apiVersion,
		Kind:        "ResourceTemplate",
		CollectionPath: func(project string) string {
			return projectPath(project, "resourcetemplates")
		},
		ProjectScoped: true,
	})()
}

// NewDriverResource creates a buzzhpc_driver resource.
func NewDriverResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_driver",
		Description: "Manages a BuzzHPC EaaS driver.",
		APIVersion:  apiVersion,
		Kind:        "Driver",
		CollectionPath: func(project string) string {
			return projectPath(project, "drivers")
		},
		ProjectScoped: true,
	})()
}

// NewConfigContextResource creates a buzzhpc_config_context resource.
func NewConfigContextResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_config_context",
		Description: "Manages a BuzzHPC EaaS configuration context.",
		APIVersion:  apiVersion,
		Kind:        "ConfigContext",
		CollectionPath: func(project string) string {
			return projectPath(project, "configcontexts")
		},
		ProjectScoped: true,
	})()
}

// NewWorkflowHandlerResource creates a buzzhpc_workflow_handler resource.
func NewWorkflowHandlerResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_workflow_handler",
		Description: "Manages a BuzzHPC EaaS workflow handler.",
		APIVersion:  apiVersion,
		Kind:        "WorkflowHandler",
		CollectionPath: func(project string) string {
			return projectPath(project, "workflowhandlers")
		},
		ProjectScoped: true,
	})()
}
