---
title: Using policies
weight: 2
---

Policies combine permissions with record ownership and business rules. A permission to edit articles need not mean permission to edit every other tenant's article.

`registrar.ContextAbility(subjectOfUser, permission.Name("edit articles"))` returns a function that converts to `auth.Ability[User]` on go.laravel.com v0.2 and later, where abilities receive the request context. On go.laravel.com v0.1, use `registrar.Ability(ctx, subjectOfUser, permission.Name("edit articles"))`, whose result converts to that version's `auth.Ability[User]`. The subject callback maps the authenticated model to its morph alias, persisted key and guard. Call `auth.Authorize` in a request or `auth.AuthorizeFor` for an explicit user.

```go
func EditArticles(r *web.Request) auth.Ability[User] {
	return permission.From(r).ContextAbility(subjectOfUser, permission.Name("edit articles"))
}
```

Compose that ability with ownership, team membership and record state checks in ordinary Go functions. `User.Can` includes `Config.Before` overrides. `HasPermissionTo` inspects actual grants and deliberately bypasses those overrides. Choose the one matching the policy's purpose.
