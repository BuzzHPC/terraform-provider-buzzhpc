terraform {
  required_providers {
    buzzhpc = {
      source  = "buzzhpc/buzzhpc"
      version = "~> 0.1"
    }
  }
}

# Configure the BuzzHPC provider.
# Set BUZZHPC_API_KEY in your environment instead of hardcoding the key.
provider "buzzhpc" {}

# Deploy a vLLM inference endpoint on BuzzHPC GPU infrastructure.
#
# vLLM Inference services run OpenAI-compatible inference endpoints on
# bare-metal GPU nodes. Any model from HuggingFace can be served, including
# Llama, Mistral, Qwen, and others. The endpoint exposes the OpenAI Chat
# Completions API once deployed.
#
# Available SKUs:
#   inference-vllm-v1      →  VLLM Inference - CA-QC-2  (H200, Quebec)
#   inference-vllm-v1-h100 →  VLLM Inference - CA-QC-1  (A40/H100, Quebec)
#
# For private/gated HuggingFace models, provide a HuggingFace token via
# the huggingface_token variable.
resource "buzzhpc_service" "llm_inference" {
  project   = "system-catalog"
  workspace = var.workspace
  name      = var.service_name

  spec = jsonencode({
    serviceProfile = {
      name          = var.sku
      systemCatalog = true
    }
    variables = [
      {
        # HuggingFace model ID to serve (e.g. "meta-llama/Llama-3.1-8B-Instruct").
        name      = "KeyX"
        valueType = "text"
        value     = var.model_id
      },
      {
        # HuggingFace API token — required for gated/private models.
        name      = "KeyAlpha"
        valueType = "text"
        value     = var.huggingface_token
      },
      {
        # Extra vLLM CLI arguments (e.g. "--max-model-len 8192 --dtype bfloat16").
        name      = "KeyY"
        valueType = "text"
        value     = var.vllm_extra_args
      },
      {
        # Number of GPUs to allocate (use >1 for tensor parallelism).
        name      = "GPU Count"
        valueType = "text"
        value     = tostring(var.gpu_count)
      },
      {
        # GPU node type.
        # CA-QC-2 supports: "H200"
        # CA-QC-1 supports: "A40", "H100"
        name      = "Node Type"
        valueType = "text"
        value     = var.node_type
      }
    ]
  })
}

output "inference_id" {
  description = "Terraform resource ID of the inference service (<project>/<workspace>/<name>)."
  value       = buzzhpc_service.llm_inference.id
}

output "inference_status" {
  description = "Current deployment status of the inference service."
  value       = jsondecode(buzzhpc_service.llm_inference.status).status
}

# ── Variables ────────────────────────────────────────────────────────────────

variable "workspace" {
  description = "Workspace within the system-catalog project."
  type        = string
  default     = "test"
}

variable "service_name" {
  description = "Unique name for the inference service."
  type        = string
  default     = "my-llm-inference"
}

variable "sku" {
  description = "Service profile SKU. Use 'inference-vllm-v1' for CA-QC-2 or 'inference-vllm-v1-h100' for CA-QC-1."
  type        = string
  default     = "inference-vllm-v1"
}

variable "node_type" {
  description = "GPU node type. 'H200' for CA-QC-2; 'A40' or 'H100' for CA-QC-1."
  type        = string
  default     = "H200"
}

variable "model_id" {
  description = "HuggingFace model ID to serve (e.g. 'meta-llama/Llama-3.1-8B-Instruct', 'mistralai/Mistral-7B-Instruct-v0.3')."
  type        = string
  default     = "facebook/opt-125m"
}

variable "gpu_count" {
  description = "Number of GPUs to allocate. Use >1 for large models requiring tensor parallelism."
  type        = number
  default     = 1
}

variable "huggingface_token" {
  description = "HuggingFace API token for accessing gated or private models. Leave empty for public models."
  type        = string
  sensitive   = true
  default     = ""
}

variable "vllm_extra_args" {
  description = "Extra vLLM CLI arguments (e.g. '--max-model-len 8192 --dtype bfloat16')."
  type        = string
  default     = ""
}
