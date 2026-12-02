---
title: Upgrading
weight: 4
---

## From PHP or Rust

This is an independent Go module. Do not point it at existing PHP tables without reviewing and migrating their schema. Team IDs use the empty string for global scope instead of SQL `NULL`. Assignment tables store string model IDs and an explicit guard namespace. Default grant primary keys remain auto-incrementing integers.

Names use `permission.Name("42")`. Primary keys use `permission.ID(42)`. `FromModel` retains the expected model kind and guard and reloads the record, so stale or wrong-kind model values cannot silently grant access.

The Go port preserves the role and permission domain, not PHP runtime mechanisms:

- `WithModels` supplies actual custom ORM types, factories and queries instead of configured class names or Eloquent inheritance.
- `WithTeam` and `Config.TeamResolver` replace process-global team state.
- `Can`, `Config.Before` and typed `Ability` policies replace automatic global Gate registration.
- Middleware accepts an authenticated subject resolver instead of looking up a named session guard itself. Passport clients need an application-provided token resolver.
- Views receive authorization results or policy functions, not Blade directives. No authorization UI is included.
- Every check reads current database state. PHP cache stores, cache reset commands, Octane listeners and model relation cache invalidation do not apply.
- Built-in commands create permissions, create roles with permissions and show role grants. Assignment commands belong in the application, where the actual user model can be loaded and validated. There is no `setup-teams` generator because team columns already exist.
- Subjects and inverse assignment methods use explicit model aliases and IDs. They do not instantiate arbitrary class names or prove those application records exist. Validate application models before assigning them.
- Query scopes inspect exact stored grants. They do not expand wildcard patterns or authorization hooks. They materialize matching model IDs before applying the native query, avoiding integer-versus-text subquery mismatches across databases. Large result sets may need application-specific joins.
- No jobs are dispatched by this package. PHP jobs and profile classes are not part of Permission's API.

## Module versions

The first release is `v0.1.0`. Later releases advance only the patch number, including breaking changes. Read the changelog before updating. The documentation alias `v1` is not a Go module major version.
