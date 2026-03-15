# AWS access key credential
resource "buzzhpc_credential" "aws" {
  project      = buzzhpc_project.example.name
  name         = "aws-creds"
  display_name = "AWS Credentials"

  spec = jsonencode({
    type     = "aws"
    provider = "aws"
    credentials = {
      accessKey = {
        access_key_id     = var.aws_access_key_id
        secret_access_key = var.aws_secret_access_key
      }
    }
  })
}

# AWS IAM role credential (cross-account)
resource "buzzhpc_credential" "aws_role" {
  project = buzzhpc_project.example.name
  name    = "aws-role-creds"

  spec = jsonencode({
    type     = "aws"
    provider = "aws"
    credentials = {
      awsRole = {
        roleArn    = "arn:aws:iam::123456789012:role/BuzzHPCRole"
        externalId = "my-external-id"
      }
    }
  })
}

# Azure credential
resource "buzzhpc_credential" "azure" {
  project = buzzhpc_project.example.name
  name    = "azure-creds"

  spec = jsonencode({
    type     = "azure"
    provider = "azure"
    credentials = {
      azure = {
        subscriptionId = var.azure_subscription_id
        tenantId       = var.azure_tenant_id
        clientId       = var.azure_client_id
        clientSecret   = var.azure_client_secret
      }
    }
  })
}

variable "aws_access_key_id"     { sensitive = true }
variable "aws_secret_access_key" { sensitive = true }
variable "azure_subscription_id" {}
variable "azure_tenant_id"       {}
variable "azure_client_id"       {}
variable "azure_client_secret"   { sensitive = true }
