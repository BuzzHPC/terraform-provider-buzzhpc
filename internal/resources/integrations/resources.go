// Package integrations provides resources for the integrations.k8smgmt.io API group.
package integrations

import (
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	apiVersion = "integrations.k8smgmt.io/v3"
	baseURL    = "/apis/integrations.k8smgmt.io/v3"
)

func projectPath(project, collection string) string {
	return fmt.Sprintf("%s/projects/%s/%s", baseURL, project, collection)
}

// NewRepositoryResource creates a buzzhpc_repository resource.
func NewRepositoryResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_repository",
		Description: "Manages a BuzzHPC git/helm repository integration.",
		APIVersion:  apiVersion,
		Kind:        "Repository",
		CollectionPath: func(project string) string {
			return projectPath(project, "repositories")
		},
		ProjectScoped: true,
	})()
}

// NewContainerRegistryResource creates a buzzhpc_container_registry resource.
func NewContainerRegistryResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_container_registry",
		Description: "Manages a BuzzHPC container registry integration.",
		APIVersion:  apiVersion,
		Kind:        "ContainerRegistry",
		CollectionPath: func(project string) string {
			return projectPath(project, "containerregistries")
		},
		ProjectScoped: true,
	})()
}

// NewSecretStoreResource creates a buzzhpc_secret_store resource.
func NewSecretStoreResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_secret_store",
		Description: "Manages a BuzzHPC secret store (Vault, AWS Secrets Manager, etc.).",
		APIVersion:  apiVersion,
		Kind:        "SecretStore",
		CollectionPath: func(project string) string {
			return projectPath(project, "secretstores")
		},
		ProjectScoped: true,
	})()
}

// NewSecretProviderClassResource creates a buzzhpc_secret_provider_class resource.
func NewSecretProviderClassResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_secret_provider_class",
		Description: "Manages a BuzzHPC secret provider class for CSI secret store.",
		APIVersion:  apiVersion,
		Kind:        "SecretProviderClass",
		CollectionPath: func(project string) string {
			return projectPath(project, "secretproviderclasses")
		},
		ProjectScoped: true,
	})()
}
