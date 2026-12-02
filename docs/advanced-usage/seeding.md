---
title: Database seeding
weight: 2
---

Create permissions before assigning them to roles. Use `FindOrCreatePermission` and `FindOrCreateRole` for seeders you expect to run more than once.

```go
edit, err := registrar.FindOrCreatePermission(ctx, "edit articles", "web")
if err != nil {
    return err
}
writer, err := registrar.FindOrCreateRole(ctx, "writer", "web")
if err != nil {
    return err
}
return registrar.GivePermissionToRole(ctx, permission.FromModel(writer), "web", permission.FromModel(edit))
```

Register the seeder with Laravel's native registrar. For teams, pass a context carrying the intended team. Seed global roles explicitly with `CreateGlobalRole` when needed. No cache reset is required. Wrap multi-step seeders in `db.Transaction` if they must be all-or-nothing.
