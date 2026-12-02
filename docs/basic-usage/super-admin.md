---
title: Defining a super-admin
weight: 8
---

We recommend using authorization checks throughout your app instead of checking role names everywhere. This lets a super-admin rule apply consistently.

Set `Config.Before` to a function returning `(handled, allowed, error)`. Return `handled=false` to continue with normal grants, `true, true, nil` to allow, or `true, false, nil` to deny. Errors propagate. For example, query the subject's `super-admin` role inside that function and allow it when present.

`User.Can`, typed `Ability` policies and permission middleware call the hook. `HasPermissionTo`, direct-grant checks and query scopes do not. This separation lets administration screens inspect actual persisted grants without receiving an unconditional super-admin answer.

For teams, a global role still needs an assignment in each team. Validate the selected team before checking it. Do not implement a hook that calls `Can` recursively.
