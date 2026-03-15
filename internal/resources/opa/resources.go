// Package opa provides resources for the opa.k8smgmt.io API group.
package opa

import (
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	apiVersion = "opa.k8smgmt.io/v3"
	baseURL    = "/apis/opa.k8smgmt.io/v3"
)

func projectPath(project, collection string) string {
	return fmt.Sprintf("%s/projects/%s/%s", baseURL, project, collection)
}

// NewOPAPolicyResource creates a buzzhpc_opa_policy resource.
func NewOPAPolicyResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_opa_policy",
		Description: "Manages a BuzzHPC OPA policy.",
		APIVersion:  apiVersion,
		Kind:        "OPAPolicy",
		CollectionPath: func(project string) string {
			return projectPath(project, "opapolicies")
		},
		ProjectScoped: true,
	})()
}

// NewOPAProfileResource creates a buzzhpc_opa_profile resource.
func NewOPAProfileResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_opa_profile",
		Description: "Manages a BuzzHPC OPA profile.",
		APIVersion:  apiVersion,
		Kind:        "OPAProfile",
		CollectionPath: func(project string) string {
			return projectPath(project, "opaprofiles")
		},
		ProjectScoped: true,
	})()
}

// NewOPAConstraintResource creates a buzzhpc_opa_constraint resource.
func NewOPAConstraintResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_opa_constraint",
		Description: "Manages a BuzzHPC OPA constraint.",
		APIVersion:  apiVersion,
		Kind:        "OPAConstraint",
		CollectionPath: func(project string) string {
			return projectPath(project, "opaconstraints")
		},
		ProjectScoped: true,
	})()
}

// NewOPAConstraintTemplateResource creates a buzzhpc_opa_constraint_template resource.
func NewOPAConstraintTemplateResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_opa_constraint_template",
		Description: "Manages a BuzzHPC OPA constraint template.",
		APIVersion:  apiVersion,
		Kind:        "OPAConstraintTemplate",
		CollectionPath: func(project string) string {
			return projectPath(project, "opaconstrainttemplates")
		},
		ProjectScoped: true,
	})()
}
