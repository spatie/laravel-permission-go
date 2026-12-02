---
title: Extending
weight: 4
---

## Adding fields to your models

You can add your own migrations to change role and permission tables, just as with any other Laravel model. Define an actual Go struct for each model and persist extra defaults in its creation factory. A description field is not included by default because not every app needs it.

## Replacing role and permission models

Your permission type implements `GrantID() any`, `GrantName() string` and `GrantGuard() string`. Your role type also implements `GrantTeam() string`. Use value structs with native Laravel model conventions, `TableName()` and `db` tags for renamed columns.

Supply all four callbacks in `permission.Models[MyRole, MyPermission]`:

```go
models := permission.Models[MyRole, MyPermission]{
    Roles: model.Query[MyRole],
    Permissions: model.Query[MyPermission],
    CreateRole: createMyRole,
    CreatePermission: createMyPermission,
}
pkg := permission.WithModels(models, func(c *permission.Config) {
    c.Tables.Roles = "my_roles"
    c.Tables.Permissions = "my_permissions"
    c.Migrate = createMyPermissionTables
})
```

The role factory has signature `func(context.Context, string, string, string) (MyRole, error)` for name, guard and team. The permission factory has signature `func(context.Context, string, string) (MyPermission, error)`. Each must persist the model and return its assigned key and supplied namespace. Do not return an unpersisted placeholder.

Retrieve the registrar with `permission.FromModels[MyRole, MyPermission](ctx)`. Every create, lookup, assignment, inherited-grant check, scope, command and returned collection uses these real model types. Query callbacks can apply application visibility scopes. Factories can call `model.Create` to retain native model lifecycle events.

`Config.Migrate` replaces the whole package schema. Supply all five tables, matching key types, unique constraints and cascading foreign keys. See the executable custom-model example in `integration_test.go`, which uses string grant keys, custom tables, factory defaults and a visibility scope. Setting a custom type name without changing persistence is not an extension mechanism.

Application model aliases and IDs stay explicit. Reusing a parent alias intentionally shares assignments. Distinct aliases keep otherwise equal IDs isolated. Laravel v0.1.0 does not override the first matching service by registering another one, so configure the models before package registration rather than appending a second registrar service.
