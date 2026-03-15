// Package ncp provides resources for the ncpserver.envmgmt.io API group.
package ncp

import (
	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	apiVersion = "ncpserver.envmgmt.io/v1"
	baseURL    = "/apis/ncpserver.envmgmt.io/v1"
)

// NewVPCResource creates a buzzhpc_vpc resource.
func NewVPCResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_vpc",
		Description: "Manages a BuzzHPC virtual private cloud (VPC).",
		APIVersion:  apiVersion,
		Kind:        "VPC",
		CollectionPath: func(_ string) string {
			return baseURL + "/vpcs"
		},
		ProjectScoped: false,
	})()
}

// NewCIDRResource creates a buzzhpc_cidr resource.
func NewCIDRResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_cidr",
		Description: "Manages a BuzzHPC CIDR block.",
		APIVersion:  apiVersion,
		Kind:        "CIDR",
		CollectionPath: func(_ string) string {
			return baseURL + "/cidrs"
		},
		ProjectScoped: false,
	})()
}

// NewVlanRangeResource creates a buzzhpc_vlan_range resource.
func NewVlanRangeResource() resource.Resource {
	return resources.NewGenericResource(resources.ResourceDef{
		TypeName:    "buzzhpc_vlan_range",
		Description: "Manages a BuzzHPC VLAN range.",
		APIVersion:  apiVersion,
		Kind:        "VlanRange",
		CollectionPath: func(_ string) string {
			return baseURL + "/vlanranges"
		},
		ProjectScoped: false,
	})()
}
