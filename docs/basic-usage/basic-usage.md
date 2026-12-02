---
title: Basic usage
weight: 1
---

Create roles and permissions before assigning them. A role groups permissions, while a permission describes an action your application checks.

```go
registrar := permission.From(ctx)
role, err := registrar.CreateRole(ctx, "writer", "web")
if err != nil {
    return err
}
edit, err := registrar.CreatePermission(ctx, "edit articles", "web")
if err != nil {
    return err
}
if err := registrar.GivePermissionToRole(ctx, permission.FromModel(role), "web", permission.FromModel(edit)); err != nil {
    return err
}
user, err := registrar.User(permission.Subject{Type: "users", ID: "42", Guard: "web"})
if err != nil {
    return err
}
if err := user.AssignRole(ctx, permission.FromModel(role)); err != nil {
    return err
}
allowed, err := user.HasPermissionTo(ctx, permission.Name("edit articles"))
```

Pass the request or job context to every operation. `CreateRole` and `CreatePermission` return `ErrAlreadyExists` for a duplicate. `FindOrCreateRole` and `FindOrCreatePermission` are useful in seeders.

Use `HasRole`, `HasAnyRole`, `HasAllRoles` and `HasExactRoles` to inspect role membership. Exact checks deduplicate repeated input references. Any-of checks return false for empty input. All-of checks return true for empty input.

`Roles`, `DirectPermissions`, `PermissionsViaRoles` and `AllPermissions` return typed model slices. All permissions are deduplicated by primary key. `RoleNames` and `PermissionNames` return name slices.

`ScopeRole` and `ScopePermission` accept an application's native model builder, morph alias, qualified model key, guard, negative-scope flag and grant references. They return a builder you can order, paginate or filter further. For example:

```go
query, err := registrar.ScopePermission(ctx, model.Query[User](), "users", "id", "web", false, permission.Name("edit articles"))
if err != nil {
    return err
}
users, err := query.Get(ctx)
```
