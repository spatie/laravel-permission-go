---
title: Custom permission check
weight: 6
---

By default, authorization checks use permissions stored in the database. `Config.Before` allows an application to supply a decision first, for example from verified token claims or a suspension rule.

The hook receives the operation context, authenticated `Subject` and requested `Ref`. Inspect its `Name()`, `ID()` and `Guard()` accessors. ID-based requests should reload the permission before comparing it with token claims. Return `(false, false, nil)` when normal checks should continue. Return `(true, allowed, nil)` for a final decision. Return an error for failures that must not be treated as ordinary denials.

`User.Can`, `Registrar.Ability` and permission middleware use this hook. Direct inspection methods do not. If you need a completely different policy, write an ordinary `auth.Ability` and choose where to call it. Laravel Go has no automatic named global Gate registration to disable.
