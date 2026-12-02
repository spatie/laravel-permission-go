---
title: Direct permissions
weight: 3
---

Permissions can be assigned directly to a user. We recommend assigning permissions through roles where possible.

```go
err := user.GivePermissionTo(ctx, permission.Name("edit articles"))
err = user.RevokePermissionTo(ctx, permission.Name("edit articles"))
err = user.SyncPermissions(ctx, permission.Name("read articles"))
```

Check each returned error. `HasDirectPermission` inspects direct assignment only. `HasPermissionTo` includes permissions inherited through roles. Removing a direct permission does not remove the same permission inherited from a role.

`HasAnyPermission` and `HasAllPermissions` check combined grants and deny unknown permissions. `HasPermissionTo` returns `ErrNotFound` for an unknown exact permission, while `CheckPermissionTo` turns only that error into a denial. Database and cancellation errors always propagate.
