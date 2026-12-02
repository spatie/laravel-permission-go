---
title: Views and authorization
weight: 9
---

Laravel Go does not use Blade directives. Pass an authorization result to your view or use a typed Laravel policy with its built-in template `can` function.

```go
allowed, err := user.Can(ctx, permission.Name("edit articles"))
if err != nil {
    return err
}
```

Use that boolean in the template or Inertia props. Hiding a button is not authorization. The endpoint must independently check the permission. Role-only presentation checks can use `HasRole`, but prefer permissions for actions.
