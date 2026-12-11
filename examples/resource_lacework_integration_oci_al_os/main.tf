terraform {
  required_providers {
    lacework = {
      source = "lacework/lacework"
    }
  }
}

provider "lacework" {}

# compartment_id and resource_name are the compartment_ocid and resource_name
# outputs of the Lacework OCI audit log Terraform module, which must have been
# applied in the home region first: creating the integration checks that the
# home region's stream exists.
resource "lacework_integration_oci_al_os" "example" {
  name = var.name
  credentials {
    fingerprint = var.fingerprint
    private_key = var.private_key
  }
  home_region    = var.home_region
  tenant_id      = var.tenant_id
  tenant_name    = var.tenant_name
  user_ocid      = var.user_ocid
  compartment_id = var.compartment_id
  resource_name  = var.resource_name
  retries        = 10
}

variable "name" {
  type    = string
  default = "OCI audit log integration example"
}

variable "fingerprint" {
  type = string
}

variable "private_key" {
  type      = string
  sensitive = true
}

variable "home_region" {
  type    = string
  default = "us-sanjose-1"
}

variable "tenant_id" {
  type = string
}

variable "tenant_name" {
  type = string
}

variable "user_ocid" {
  type = string
}

variable "compartment_id" {
  type = string
}

variable "resource_name" {
  type = string
}

output "name" {
  value = lacework_integration_oci_al_os.example.name
}
