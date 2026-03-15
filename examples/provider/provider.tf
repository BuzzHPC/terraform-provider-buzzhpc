terraform {
  required_providers {
    buzzhpc = {
      source  = "buzzhpc/buzzhpc"
      version = "~> 0.1"
    }
  }
}

# Configure the BuzzHPC provider.
# The api_key can also be set via the BUZZHPC_API_KEY environment variable.
provider "buzzhpc" {
  api_key         = var.buzzhpc_api_key
  default_project = "my-project"
}

variable "buzzhpc_api_key" {
  description = "BuzzHPC API key"
  type        = string
  sensitive   = true
}
