// Package servicemesh provides resources for the servicemesh.k8smgmt.io API group.
package servicemesh

import (
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	apiVersion = "servicemesh.k8smgmt.io/v3"
	baseURL    = "/apis/servicemesh.k8smgmt.io/v3"
)

func projectPath(project, collection string) string {
	return fmt.Sprintf("%s/projects/%s/%s", baseURL, project, collection)
}

// NewMeshProfileResource creates a buzzhpc_mesh_profile resource.
func NewMeshProfileResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_mesh_profile",
		Description: "Manages a BuzzHPC service mesh profile.",
		APIVersion:  apiVersion,
		Kind:        "MeshProfile",
		CollectionPath: func(project string) string {
			return projectPath(project, "meshprofiles")
		},
		ProjectScoped: true,
	})()
}

// NewClusterMeshPolicyResource creates a buzzhpc_cluster_mesh_policy resource.
func NewClusterMeshPolicyResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_cluster_mesh_policy",
		Description: "Manages a BuzzHPC cluster-level service mesh policy.",
		APIVersion:  apiVersion,
		Kind:        "ClusterMeshPolicy",
		CollectionPath: func(project string) string {
			return projectPath(project, "clustermeshpolicies")
		},
		ProjectScoped: true,
	})()
}

// NewNamespaceMeshPolicyResource creates a buzzhpc_namespace_mesh_policy resource.
func NewNamespaceMeshPolicyResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_namespace_mesh_policy",
		Description: "Manages a BuzzHPC namespace-level service mesh policy.",
		APIVersion:  apiVersion,
		Kind:        "NamespaceMeshPolicy",
		CollectionPath: func(project string) string {
			return projectPath(project, "namespacemeshpolicies")
		},
		ProjectScoped: true,
	})()
}
