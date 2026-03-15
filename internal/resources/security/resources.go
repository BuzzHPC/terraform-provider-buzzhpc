// Package security provides resources for the security.k8smgmt.io API group.
package security

import (
	"fmt"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	apiVersion = "security.k8smgmt.io/v3"
	baseURL    = "/apis/security.k8smgmt.io/v3"
)

func projectPath(project, collection string) string {
	return fmt.Sprintf("%s/projects/%s/%s", baseURL, project, collection)
}

// NewClusterNetworkPolicyResource creates a buzzhpc_cluster_network_policy resource.
func NewClusterNetworkPolicyResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_cluster_network_policy",
		Description: "Manages a BuzzHPC cluster-level network policy.",
		APIVersion:  apiVersion,
		Kind:        "ClusterNetworkPolicy",
		CollectionPath: func(project string) string {
			return projectPath(project, "clusternetworkpolicies")
		},
		ProjectScoped: true,
	})()
}

// NewNamespaceNetworkPolicyResource creates a buzzhpc_namespace_network_policy resource.
func NewNamespaceNetworkPolicyResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_namespace_network_policy",
		Description: "Manages a BuzzHPC namespace-level network policy.",
		APIVersion:  apiVersion,
		Kind:        "NamespaceNetworkPolicy",
		CollectionPath: func(project string) string {
			return projectPath(project, "namespacenetworkpolicies")
		},
		ProjectScoped: true,
	})()
}

// NewNetworkPolicyProfileResource creates a buzzhpc_network_policy_profile resource.
func NewNetworkPolicyProfileResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_network_policy_profile",
		Description: "Manages a BuzzHPC network policy profile.",
		APIVersion:  apiVersion,
		Kind:        "NetworkPolicyProfile",
		CollectionPath: func(project string) string {
			return projectPath(project, "networkpolicyprofiles")
		},
		ProjectScoped: true,
	})()
}
