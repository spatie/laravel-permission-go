---
title: Console commands
weight: 11
---

The package registers these Laravel Go commands. Flags precede positional arguments:

```sh
go run . permission:create-permission --guard=web "edit articles"
go run . permission:create-role --guard=web --permissions="edit articles|read articles" writer
go run . permission:show --guard=web
```

With teams enabled, `create-role` and `show` accept `--team-id`. `create-role` creates missing permissions and attaches them transactionally. Existing grants are preserved. Duplicate creation is idempotent.

`show` lists roles and their permissions for the selected guard and team, including global roles. It does not include every guard automatically or render the PHP command's permission-by-role matrix.

There is no cache-reset command because grants are not cached. No setup-teams command is needed because team columns always exist. Write assignment commands in your application so they load and validate its real user model before calling `AssignRole`. Laravel applications can replace a package command by registering another command with the same name.
