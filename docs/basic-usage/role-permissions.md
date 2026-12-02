---
title: Roles and permissions
weight: 2
---

Assign roles to a user and permissions to a role. Users inherit every permission from their assigned roles.

```go
err := user.AssignRole(ctx, permission.Name("writer"), permission.Name("editor"))
err = user.RemoveRole(ctx, permission.Name("writer"))
err = user.SyncRoles(ctx, permission.Name("editor"))
err = registrar.GivePermissionToRole(ctx, permission.Name("editor"), "web", permission.Name("edit articles"))
err = registrar.RevokePermissionFromRole(ctx, permission.Name("editor"), "web", permission.Name("edit articles"))
err = registrar.SyncRolePermissions(ctx, permission.Name("editor"), "web", permission.Name("publish articles"))
```

Check each error before continuing. A sync replaces only the selected subject's assignments in the active guard and team. Calling it with no references clears that set. Every reference is resolved before mutation, and the operation is transactional. Repeated assignment is idempotent.

`RolePermissions` returns the role's configured permission model type. `RoleHasPermission` checks exact or wildcard role grants. `DeleteRole` and `DeletePermission` cascade through their pivot records.

## Assigning models from a role or permission

`AssignRoleToModels`, `RemoveRoleFromModels` and `SyncRoleModels` accept a role reference, guard, explicit model alias and model IDs. The permission equivalents are `AssignPermissionToModels`, `RemovePermissionFromModels` and `SyncPermissionModels`.

`AssignedToRole` and `AssignedToPermission` return direct subject identities in the active team. Load your actual application models using those IDs. Validate their existence before assigning them. Sync affects only that morph alias, guard and team, preserving every other model and team.
