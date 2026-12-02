---
title: Introduction
weight: 1
---

This package allows you to manage user permissions and roles in a database.

Think of a `Permission` as a specific ability your app checks for, such as `edit articles`. Think of a `Role` as a named group of permissions that can be assigned to users or other models.

Once installed you can do stuff like this, handling each returned error:

```go
err := user.GivePermissionTo(ctx, permission.Name("edit articles"))
err = user.AssignRole(ctx, permission.Name("writer"))
err = registrar.GivePermissionToRole(ctx, permission.Name("writer"), "web", permission.Name("edit articles"))
```

Every guard has its own set of permissions and roles. Read about [multiple guards](basic-usage/multiple-guards.md).

Use `user.Can` or a typed Laravel policy to authorize a request. Use `HasPermissionTo` to inspect stored grants without a super-admin override. Start with [installation](installation-laravel.md) and [basic usage](basic-usage/basic-usage.md).
