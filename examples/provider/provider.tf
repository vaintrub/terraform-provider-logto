terraform {
  required_providers {
    logto = {
      source  = "vaintrub/logto"
      version = "~> 0.1"
    }
  }
}

# Configure the Logto Provider
# Credentials can be provided via environment variables:
# - LOGTO_ENDPOINT
# - LOGTO_M2M_APP_ID
# - LOGTO_M2M_APP_SECRET
provider "logto" {
  endpoint       = var.logto_endpoint
  m2m_app_id     = var.logto_m2m_app_id
  m2m_app_secret = var.logto_m2m_app_secret
}

variable "logto_endpoint" {
  type        = string
  description = "Logto API endpoint URL"
  default     = "http://localhost:3001"
}

variable "logto_m2m_app_id" {
  type        = string
  description = "Logto M2M application ID"
  sensitive   = true
}

variable "logto_m2m_app_secret" {
  type        = string
  description = "Logto M2M application secret"
  sensitive   = true
}
