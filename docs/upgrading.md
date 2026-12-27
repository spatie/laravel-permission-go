---
title: Upgrading
weight: 6
---

## Upgrading to v0.1.7

This release requires Laravel Go v0.7.0. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred names on your application models and resource routes, optional command and job methods, and decimal comparisons. The built-in role and permission models explicitly name their tables. No Permission database migration is needed.

## Upgrading to v0.1.3

This version requires Laravel Go v0.2.0 or newer. Remove the context argument when creating `registrar.Ability`. Pass the current context to `auth.AuthorizeFor(ctx, user, ability)` or invoke the ability as `ability(ctx, user)`. Permission checks now use the invocation context rather than capturing one when the ability is created.

## From PHP

This is an independent Go module. Its own schema differs from PHP's: team IDs use the empty string for global scope instead of SQL `NULL`, and assignment tables store string model IDs and an explicit guard namespace. Default grant primary keys remain auto-incrementing integers.

To share the tables of an existing PHP application instead, configure the package with `PHPTables` and bind `PHPModels`:

```go
permission.WithModels(permission.PHPModels(), permission.PHPTables, func(c *permission.Config) {
	c.Migrate = func(context.Context) error { return nil }
})
```

Assignments then read and write the pivots as PHP does: `(role_id, model_type, model_id)` without a guard column, matching the guard through the joined role or permission, and `team_id` only with teams on, where a global role has a `NULL` team. `PHPRole` and `PHPPermission` write `created_at` and `updated_at`. Use `permission.FromModels[permission.PHPRole, permission.PHPPermission](ctx)` and its `For` method, since `From` and the one-call shortcuts use the Go models. Store the model type PHP stores, such as `App\Models\User`, by giving your model a `MorphName`. Keep `Migrate` empty while PHP owns the migration. Without it, the built-in migration creates PHP's tables.

The PHP package keeps a permission cache. Configure `permission.ForgetCachedPermissions(permission.ForgetPHPCache)` as another option when both applications use the same cache store and prefix. See [cache](advanced-usage/cache.md) for custom cache layouts and transaction behavior.

Names use `permission.Name("42")`. Primary keys use `permission.ID(42)`. `FromModel` retains the expected model kind and guard and reloads the record, so stale or wrong-kind model values cannot silently grant access.

Use the following Go APIs in place of PHP's runtime features:

- `WithModels` supplies actual custom ORM types, factories and queries instead of configured class names or Eloquent inheritance.
- `WithTeam` and `Config.TeamResolver` replace process-global team state.
- `Can`, `Config.Before` and typed `Ability` policies replace automatic global Gate registration.
- Middleware accepts an authenticated subject resolver instead of looking up a named session guard itself. Passport clients need an application-provided token resolver.
- Views receive authorization results or policy functions, not Blade directives. No authorization UI is included.
- Every check reads current database state. PHP cache stores, cache reset commands, Octane listeners and model relation cache invalidation do not apply.
- Built-in commands create permissions, create roles with permissions and show role grants. Assignment commands belong in the application, where the actual user model can be loaded and validated. There is no `setup-teams` generator because team columns already exist.
- Use `AssignRole`, `HasRole`, `HasPermissionTo`, `CheckPermissionTo` and `Can` with your saved user model. Use `For` for an explicit guard or reusable grants.
- Query scopes inspect stored grants. They do not expand wildcard patterns or authorization hooks.

## Module versions

The first release is `v0.1.0`. Later releases advance only the patch number, including breaking changes. Read the changelog before updating. The documentation alias `v1` is not a Go module major version.
