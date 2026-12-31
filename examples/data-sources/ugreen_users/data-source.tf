data "ugreen_users" "all" {}

output "admin_uids" {
  value = [
    for user in data.ugreen_users.all.users : user.uid
    if user.role == "admin"
  ]
}
