// Package infra provides resources for the infra.k8smgmt.io API group.
package infra

import (
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	apiVersion = "infra.k8smgmt.io/v3"
	baseURL    = "/apis/infra.k8smgmt.io/v3"
)

func projectPath(project, collection string) string {
	return fmt.Sprintf("%s/projects/%s/%s", baseURL, project, collection)
}

// NewClusterResource creates a buzzhpc_cluster resource.
func NewClusterResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_cluster",
		Description: "Manages a BuzzHPC Kubernetes cluster. Supports AWS EKS, AKS, GKE, vSphere MKS, EKSABM, and imported clusters.",
		APIVersion:  apiVersion,
		Kind:        "Cluster",
		CollectionPath: func(project string) string {
			return projectPath(project, "clusters")
		},
		ProjectScoped: true,
	})()
}

// NewNamespaceResource creates a buzzhpc_namespace resource.
func NewNamespaceResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_namespace",
		Description: "Manages a BuzzHPC namespace within a project.",
		APIVersion:  apiVersion,
		Kind:        "Namespace",
		CollectionPath: func(project string) string {
			return projectPath(project, "namespaces")
		},
		ProjectScoped: true,
	})()
}

// NewBlueprintResource creates a buzzhpc_blueprint resource.
func NewBlueprintResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_blueprint",
		Description: "Manages a BuzzHPC blueprint. Blueprints define the configuration template applied to clusters.",
		APIVersion:  apiVersion,
		Kind:        "Blueprint",
		CollectionPath: func(project string) string {
			return projectPath(project, "blueprints")
		},
		ProjectScoped: true,
	})()
}

// NewCredentialResource creates a buzzhpc_credential resource.
func NewCredentialResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_credential",
		Description: "Manages a BuzzHPC cloud credential. Supports AWS access key, AWS role, Azure, GCP, Minio, SSH, and vSphere credentials.",
		APIVersion:  apiVersion,
		Kind:        "Credentials",
		CollectionPath: func(project string) string {
			return projectPath(project, "credentials")
		},
		ProjectScoped: true,
	})()
}

// NewAddonResource creates a buzzhpc_addon resource.
func NewAddonResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_addon",
		Description: "Manages a BuzzHPC add-on that can be installed on clusters.",
		APIVersion:  apiVersion,
		Kind:        "Addon",
		CollectionPath: func(project string) string {
			return projectPath(project, "addons")
		},
		ProjectScoped: true,
	})()
}

// NewAddonOverrideResource creates a buzzhpc_addon_override resource.
func NewAddonOverrideResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_addon_override",
		Description: "Manages a BuzzHPC add-on override.",
		APIVersion:  apiVersion,
		Kind:        "AddonOverride",
		CollectionPath: func(project string) string {
			return projectPath(project, "addonoverrides")
		},
		ProjectScoped: true,
	})()
}

// NewGatewayResource creates a buzzhpc_gateway resource.
func NewGatewayResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_gateway",
		Description: "Manages a BuzzHPC gateway for cluster connectivity.",
		APIVersion:  apiVersion,
		Kind:        "Gateway",
		CollectionPath: func(project string) string {
			return projectPath(project, "gateways")
		},
		ProjectScoped: true,
	})()
}

// NewFleetPlanResource creates a buzzhpc_fleet_plan resource.
func NewFleetPlanResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_fleet_plan",
		Description: "Manages a BuzzHPC fleet plan for multi-cluster operations.",
		APIVersion:  apiVersion,
		Kind:        "FleetPlan",
		CollectionPath: func(project string) string {
			return projectPath(project, "fleetplans")
		},
		ProjectScoped: true,
	})()
}

// NewBaremetalMachineResource creates a buzzhpc_baremetal_machine resource.
func NewBaremetalMachineResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_baremetal_machine",
		Description: "Manages a BuzzHPC bare metal machine.",
		APIVersion:  apiVersion,
		Kind:        "BaremetalMachine",
		CollectionPath: func(project string) string {
			return projectPath(project, "baremetalmachines")
		},
		ProjectScoped: true,
	})()
}
