---
title: Cache
weight: 1
---

The PHP package caches permission definitions and loaded model relations. This Go port intentionally reads current database grants on each check. Permission changes, direct SQL updates and team switches are immediately visible to subsequent reads within the database's transaction isolation rules.

There is no shared permission cache, cache key, TTL, cache store, reset listener or cache-reset command to configure. Separate applications and requests do not share loaded permission state. Custom query callbacks must preserve that property and be safe for concurrent use.

Applications that cache an authorization result own its invalidation. Include guard, morph alias, subject ID and team in any cache key, and do not retain a request context in a global cache.
