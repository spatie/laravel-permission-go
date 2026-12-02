---
title: Installation in Laravel Go
weight: 2
---

Install the package with Go modules:

```sh
go get github.com/spatie/laravel-permission-go@v0.1.0
```

Add the package to your application's `bootstrap/app.go`:

```go
Packages: []laravel.Package{
    permission.New(func(c *permission.Config) {
        c.Teams = true
        c.Wildcard = true
    }),
},
```

Import `github.com/spatie/laravel-permission-go` as `permission`. Then run your application's migrations:

```sh
go run . migrate
```

The registrar supplies forward-only migrations for `roles`, `permissions`, `role_has_permissions`, `model_has_roles` and `model_has_permissions`. There is no config publishing or automatic package discovery. Your user model needs no embedded trait.

## Configuration

Environment defaults are `PERMISSION_TEAMS=false`, `PERMISSION_WILDCARD=false`, `PERMISSION_EVENTS=false` and `PERMISSION_GUARD=web`. Invalid booleans stop startup. Explicit callbacks run after valid environment settings.

`Config.Tables` and `Config.Columns` customize schema names. Custom role and permission tables require matching ORM `TableName` methods. Changed columns require matching model `db` tags. For additional fields or non-integer grant keys, supply the complete `Config.Migrate` function and [replacement models](advanced-usage/extending.md) before the first migration.

The built-in schema always includes team columns, so enabling teams later does not require a second migration. Changing the meaning of existing assignments still requires an application-owned data migration. Do not edit migrations already run in production.
