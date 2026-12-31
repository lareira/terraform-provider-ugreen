resource "ugreen_user" "alice" {
  username = "alice"
  password = var.alice_password
  role     = "users"

  email                = "alice@example.com"
  description          = "Backup operator"
  enable_home_dir      = true
  deny_change_password = false
  directory_quota      = 100
  directory_quota_unit = "GB"
  groups               = ["family"]
}

variable "alice_password" {
  type      = string
  sensitive = true
}

# An existing account can be adopted by uid:
#   terraform import ugreen_user.alice 1000
