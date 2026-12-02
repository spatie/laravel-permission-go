---
title: Errors
weight: 7
---

Use standard Go errors instead of exceptions. Match the exported sentinel with `errors.Is`, including when an operation wraps it.

- `ErrNotFound` means the role or exact permission is absent from the requested guard or visible team.
- `ErrAlreadyExists` means a duplicate name in the same namespace.
- `ErrGuardMismatch` means a model reference carries a different guard.
- `ErrInvalid` means invalid identity, schema configuration or wrong-kind model reference.
- `ErrWildcard` means an empty wildcard component or subpart.

`HasPermissionTo` returns an error for an unknown exact permission. `CheckPermissionTo` and `Can` deny it instead. Unknown roles return false from `HasRole`. Neither check suppresses database failures or cancellation.

Middleware returns 401 for guests and 403 for ordinary denials without including required grant names. Unexpected errors become server failures. Customize application error rendering when needed, without revealing another tenant's records or configured permissions.
