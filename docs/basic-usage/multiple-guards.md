---
title: Using multiple guards
weight: 4
---

When using multiple guards they act like namespaces for permissions and roles. Every guard has its own set of permissions and roles that can be assigned to its users.

Set `Subject.Guard` explicitly or use `Config.DefaultGuard`, which defaults to `web`. An empty guard argument to creation or lookup uses that default. It does not infer the guard from a PHP model class.

```go
apiUser, err := registrar.User(permission.Subject{Type: "users", ID: "42", Guard: "api"})
```

`FromModel` retains the model's guard. Passing an API permission to a web subject returns `ErrGuardMismatch`. Looking up a bare name or ID in another namespace cannot grant access. Authentication guard selection belongs in your subject resolver, separately from this authorization namespace.
