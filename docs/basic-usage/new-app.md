---
title: Starting a new app
weight: 12
---

Start with an official Laravel Go application. Register this package and your database driver, run migrations, then seed permissions describing actions such as `edit articles` and `publish articles`.

Group permissions into roles, assign those roles to authenticated user models, and check permissions in policies. Your user model needs no package-specific embedded struct. Create its `Subject` using a stable morph alias, its persisted key, and the intended guard.

Test an allowed user, an unrelated user and a guest through each protected route. If using teams, repeat the same permission check from a different team.
