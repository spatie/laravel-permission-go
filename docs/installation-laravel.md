---
title: Installation in Laravel Go
weight: 4
---

## Upgrading to v0.1.7

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

Install the package with Go modules:

```sh
go get github.com/spatie/laravel-permission-go@v0.1.7
```

Add the package to your application's `bootstrap/app.go`:

```go
func Options() laravel.Options {
	return laravel.Options{Packages: []laravel.Package{
		permission.New(),
	}}
}
```

Import `github.com/spatie/laravel-permission-go` as `permission` and alias `go.laravel.com` as `laravel`. Then run your application's migrations:

```sh
go run . migrate
```

This creates the `roles`, `permissions`, `role_has_permissions`, `model_has_roles` and `model_has_permissions` tables.

## Configuration

You can customize the configuration with a callback to `permission.New`. Teams, wildcard permissions and events are disabled by default. The default guard is `web`.

`Config.Tables` and `Config.Columns` customize schema names. Custom role and permission tables require matching ORM `TableName` methods. Changed columns require matching model `db` tags. For additional fields or non-integer grant keys, supply the complete `Config.Migrate` function and [replacement models](advanced-usage/extending.md) before the first migration.

The built-in schema includes team columns, so enabling teams later does not require a second migration.
