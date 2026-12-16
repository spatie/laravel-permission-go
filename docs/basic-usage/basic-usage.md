---
title: Basic usage
weight: 1
---

## Prepare your model

Use your application's saved user model. No embedded base model or trait is required. The package uses its native primary key and morph name. Implement `MorphName() string` if existing assignments use another alias.

## Create roles and permissions

This package allows users to be associated with permissions and roles. A permission is a specific ability, and a role is a named group of permissions.

Create them with the registrar:

```go
func createGrants(ctx context.Context) error {
	registrar := permission.From(ctx)
	if _, err := registrar.CreateRole(ctx, "writer", "web"); err != nil {
		return err
	}
	_, err := registrar.CreatePermission(ctx, "edit articles", "web")
	return err
}
```

Import `context` and `github.com/spatie/laravel-permission-go` for these examples.

## Assign a permission to a role

A permission can be assigned to a role using `GivePermissionToRole`:

```go
func allowEditing(ctx context.Context) error {
	return permission.From(ctx).GivePermissionToRole(ctx,
		permission.Name("writer"), "web", permission.Name("edit articles"))
}
```

## Sync permissions to a role

Multiple permissions can be synced to a role:

```go
func syncWriterPermissions(ctx context.Context) error {
	return permission.From(ctx).SyncRolePermissions(ctx,
		permission.Name("writer"), "web",
		permission.Name("edit articles"), permission.Name("delete articles"))
}
```

## Remove permission from a role

```go
func revokeEditing(ctx context.Context) error {
	return permission.From(ctx).RevokePermissionFromRole(ctx,
		permission.Name("writer"), "web", permission.Name("edit articles"))
}
```

## Guard name

If you're using multiple guards, select the guard when creating roles and permissions. The default is `web`. See [using multiple guards](multiple-guards.md).

## Get permissions for a user

Use `permission.For` to retrieve the user's roles and permissions:

```go
func allPermissions(ctx context.Context, user *User) ([]permission.Permission, error) {
	grants, err := permission.For(ctx, user)
	if err != nil {
		return nil, err
	}
	return grants.AllPermissions(ctx)
}
```

`DirectPermissions` returns only directly assigned permissions. `PermissionsViaRoles` returns inherited permissions. `AllPermissions` combines both.

For native relationship loading, declare the fields on your model:

```go
type User struct {
	ID          int64                   `json:"id"`
	Roles       []permission.Role       `json:"roles,omitzero" model:"morph_to_many,name=model,table=model_has_roles,related_column=role_id"`
	Permissions []permission.Permission `json:"permissions,omitzero" model:"morph_to_many,name=model,table=model_has_permissions,related_column=permission_id"`
}
```

Constrain relationship reads to the selected guard and team:

```go
func loadGrants(ctx context.Context, user *User) error {
	grants, err := permission.For(ctx, user)
	if err != nil {
		return err
	}
	if err := model.LoadWhere(ctx, user, "roles", grants.RoleScope(ctx)); err != nil {
		return err
	}
	return model.LoadWhere(ctx, user, "permissions", grants.DirectPermissionScope(ctx))
}
```

Import `go.laravel.com/model`. Bare relationship loading does not apply the package's guard or team rules. Use `Can` for authorization rather than trusting previously loaded fields.

## Scopes

Use `ScopeRole` or `ScopePermission` to find users with a role or permission:

```go
func editors(ctx context.Context) ([]User, error) {
	query, err := permission.From(ctx).ScopePermission(ctx, model.Query[User](),
		"user", "users.id", "web", false, permission.Name("edit articles"))
	if err != nil {
		return nil, err
	}
	return query.Get(ctx)
}
```

Use your model's morph name and qualified key. Pass true instead of false to find users without the specified grant. You can order, count or paginate the returned query.

## Model calls

Roles and permissions are Laravel Go models. Use `model.Query[permission.Role]()` and `model.Query[permission.Permission]()` with the framework's usual query methods. With replacement models, query your own types instead.

## Counting users having a role

Call `Count(ctx)` on the query returned by `ScopeRole` to count users with a role without loading the users.
