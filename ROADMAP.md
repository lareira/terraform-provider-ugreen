# Terraform Provider Roadmap

Coverage is added one slice at a time, and only for operations the
[`ugreen-go`](https://github.com/lareira/ugreen-go) SDK already exposes: the
provider never sends raw requests of its own.

Status: `done`, `wip`, `planned`, `blocked`.

## v0.1.0 — accounts

| Surface | Shape | Status | Notes |
| --- | --- | --- | --- |
| `ugreen_user` | resource | done | CRUD, import by uid, read-modify-write update, sealed-password delete, group membership reported as computed |
| `ugreen_users` | data source | done | account listing with role, quota, and groups |
| Provider authentication | config | done | env fallbacks, certificate pinning, single-flight re-auth inherited from the SDK |

## v0.2.0 — groups and shares

| Surface | Shape | Status | Notes |
| --- | --- | --- | --- |
| `ugreen_user_group` | resource | planned | membership by name; built-in groups are role-assigned |
| `ugreen_shared_folder` | resource | planned | create/update/delete, quota, protocol visibility |
| `ugreen_shared_folder_permissions` | data source | planned | per-path ACL inspection |
| `ugreen_shared_folders` | data source | planned | share inventory |

## v0.3.0 — storage

| Surface | Shape | Status | Notes |
| --- | --- | --- | --- |
| `ugreen_storage_volumes` | data source | planned | `volumes.List` |
| `ugreen_storage_volume_usage` | data source | planned | `volumes.Usage` |
| disks and pools | data source | blocked | the SDK does not model pools or disks yet |

## v0.4.0 — iSCSI

| Surface | Shape | Status | Notes |
| --- | --- | --- | --- |
| `ugreen_iscsi_lun` | resource | planned | password-protected delete |
| `ugreen_iscsi_target` | resource | planned | mapping, CHAP, enable/disable |
| `ugreen_iscsi_group` | resource | planned | initiator groups |
| `ugreen_iscsi_settings` | resource | planned | global port/enable settings |

## Deliberately out of scope

Resources for transient or destructive actions stay in the CLI, not in
Terraform state: firmware updates, reboot/reset, diagnostics, log and recycle
bin maintenance, task control, and app start/stop. File-service control
(SMB/FTP/NFS/rsync/WebDAV), domain join/LDAP, and terminal services are
blocked until the SDK models them.
