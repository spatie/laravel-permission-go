---
title: Middleware
weight: 7
---

Protect routes with permission, role or role-or-permission middleware. Supply a resolver that reads the authenticated session or a verified token:

```go
gate := permission.Authorize(func(r *web.Request) (*permission.Subject, error) {
    user := auth.User[User](r)
    if user == nil {
        return nil, nil
    }
    return &permission.Subject{Type: "users", ID: fmt.Sprint(user.ID), Guard: "web"}, nil
})
handler := web.Handler(editArticle)
route.Get("/articles/edit", handler.Through(gate.Permissions(permission.Name("edit articles"))))
```

Use your application's actual authenticated model and authentication middleware. `auth.User` returns the user installed by the session or token layer, not one loaded from an untrusted ID header.

`Permissions`, `Roles` and `RolesOrPermissions` accept variadic references. Multiple references mean OR. Guests receive HTTP 401, authenticated subjects lacking access receive 403, and database failures remain server errors. Permission middleware calls `Can`, so `Config.Before` applies. Role-only middleware does not invoke permission overrides.

For replacement models, use `permission.Authorization[MyRole, MyPermission]{Resolve: resolve}`. Team-selection middleware must run before authorization and pass `request.WithContext(permission.WithTeam(request, trustedTeamID))` to the next handler.
