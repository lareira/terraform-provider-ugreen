terraform {
  required_providers {
    ugreen = {
      source = "lareira/ugreen"
    }
  }
  required_version = ">= 1.5.0"
}

# The provider authenticates once and reuses the session; the SDK
# re-authenticates automatically when the NAS expires it.
provider "ugreen" {
  host = "192.0.2.20" # or UGREEN_HOST=https://nas.local:9443

  username = "admin"          # or UGREEN_USER
  password = var.nas_password # or UGREEN_PASSWORD

  # A self-signed NAS certificate is skipped or, preferably, pinned:
  # certificate_fingerprint = "aabbccdd..."
  insecure_skip_verify = true
}

variable "nas_password" {
  type      = string
  sensitive = true
}
