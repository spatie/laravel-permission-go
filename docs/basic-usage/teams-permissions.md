---
title: Teams permissions
weight: 5
---

When enabled, teams permissions offers flexible control for a variety of scenarios. Enable `Config.Teams` at registration, then derive the active team from trusted application state.

```go
ctx := permission.WithTeam(request, selectedTeamID)
allowed, err := user.HasPermissionTo(ctx, permission.Name("edit articles"))
```

The caller must verify membership of the selected team. A context team ID does not prove membership. Never copy an unvalidated query parameter into team context.

## Creating roles

`CreateRole` uses the context's team. `CreateGlobalRole` creates a role whose empty team ID allows assignment in any team. Role names are unique within a guard and owning team. If a global and local role share a name, name lookup selects the lowest primary key. Use an ID or `FromModel` to select the exact role.

Global roles are assignable in every team, but their user assignments remain team-specific. Assigning a global role in team A does not grant it in team B. A team-owned role is not visible or assignable from another team.

## Changing the active team

Create another context with `WithTeam`. No relation cache needs clearing, and another request cannot observe your team switch. `Config.TeamResolver` can replace the default context lookup with your own trusted resolver. It must be safe for concurrent use.

`TeamIDs` lists the subject's persisted role-assignment teams. `ScopeTeam` filters an application's model builder by any supplied team IDs. It takes a context for the database lookup and a negative flag for models outside those teams. These APIs inspect assignments, not membership in an external team model.
