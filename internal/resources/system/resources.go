// Package system provides resources for the system.k8smgmt.io API group.
package system

import (
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	apiVersion = "system.k8smgmt.io/v3"
	baseURL    = "/apis/system.k8smgmt.io/v3"
)

// NewOrganizationResource creates a buzzhpc_organization resource.
func NewOrganizationResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_organization",
		Description: "Manages a BuzzHPC organization.",
		APIVersion:  apiVersion,
		Kind:        "Organization",
		CollectionPath: func(_ string) string {
			return baseURL + "/organizations"
		},
		ProjectScoped: false,
	})()
}

// NewProjectResource creates a buzzhpc_project resource.
func NewProjectResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_project",
		Description: "Manages a BuzzHPC project. Projects are namespaces that group clusters and other resources.",
		APIVersion:  apiVersion,
		Kind:        "Project",
		CollectionPath: func(_ string) string {
			return baseURL + "/projects"
		},
		ProjectScoped: false,
	})()
}

// NewPartnerResource creates a buzzhpc_partner resource.
func NewPartnerResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_partner",
		Description: "Manages a BuzzHPC partner (reseller/tenant) entity.",
		APIVersion:  apiVersion,
		Kind:        "Partner",
		CollectionPath: func(_ string) string {
			return baseURL + "/partners"
		},
		ProjectScoped: false,
	})()
}

// NewRoleResource creates a buzzhpc_role resource.
func NewRoleResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_role",
		Description: "Manages a BuzzHPC RBAC role.",
		APIVersion:  apiVersion,
		Kind:        "Role",
		CollectionPath: func(_ string) string {
			return baseURL + "/roles"
		},
		ProjectScoped: false,
	})()
}

// NewCustomRoleResource creates a buzzhpc_custom_role resource.
func NewCustomRoleResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_custom_role",
		Description: "Manages a BuzzHPC custom RBAC role.",
		APIVersion:  apiVersion,
		Kind:        "CustomRole",
		CollectionPath: func(_ string) string {
			return baseURL + "/customroles"
		},
		ProjectScoped: false,
	})()
}
