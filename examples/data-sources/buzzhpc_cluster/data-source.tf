# Look up an existing cluster
data "buzzhpc_cluster" "existing" {
  project = "my-project"
  name    = "prod-eks"
}

output "cluster_status" {
  value = data.buzzhpc_cluster.existing.status
}

# List all clusters in a project
data "buzzhpc_clusters" "all" {
  project = "my-project"
}

output "cluster_names" {
  value = [for c in data.buzzhpc_clusters.all.clusters : c.name]
}
