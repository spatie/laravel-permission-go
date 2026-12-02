---
title: Wildcard permissions
weight: 6
---

When enabled, wildcard permissions offer a flexible representation for a variety of permission schemes. The syntax is inspired by Apache Shiro. Enable `Config.Wildcard` or `PERMISSION_WILDCARD=true`.

## Wildcard syntax

A wildcard permission string contains one or more dot-separated parts, such as `posts.create.1`. The meaning of each part depends on your application. You can use as many parts as you like.

Create a permission pattern before assigning it. Assigning `posts` permits every descendant, including `posts.create` and `posts.edit.4`. Assigning `posts.*` requires at least one more component, so it does not imply the bare `posts` permission.

The `*` means ALL, not ANY. Possessing `posts.edit` does not permit a check for `posts.*`.

## Subparts

Commas provide alternatives within each component. `posts,users.create,view.1,4,6` permits `users.view.4`, but not `users.view.5`. Empty components or subparts, such as `posts..edit` or `posts.edit,`, return `ErrWildcard`.

The PHP implementation allows wildcard checks for names not stored as individual rows. This Go port follows that behavior, even though parts of the PHP documentation advise creating every checked name. ID and model-reference checks still reload the requested permission first.

Replace `Config.Matcher` with an implementation of `Validate` and `Implies` to change delimiters or matching rules. Errors from either method propagate to callers.
