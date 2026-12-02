---
title: Events
weight: 5
---

Events are disabled by default because not every app needs them. Enable `Config.Events` or `PERMISSION_EVENTS=true`.

The package dispatches `RoleAttached`, `RoleDetached`, `PermissionAttached` and `PermissionDetached` through Laravel's event dispatcher. Each event contains the IDs actually added or removed. Duplicate attachment does not emit another attachment event.

Role events contain the subject and active team. Permission events contain either the subject for direct grants or `RoleID` for grants attached to a role, plus team and permission IDs. IDs are strings so custom grant key types remain usable.

Register listeners using `laravel.Listen`. Laravel runs normal listeners after the outer database transaction commits. Rolled-back changes do not reach those listeners. Use `laravel.ListenAtDispatch` only when the listener must participate in the transaction, and account for side effects if it later rolls back. Model factories using `model.Create` also retain Laravel's native model events.
