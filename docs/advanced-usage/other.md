---
title: Other
weight: 12
---

## Long-running workers

Registrars belong to an application and hold configuration, not request identities or a global active team. Pass the job's context, and attach a validated team with `WithTeam` before performing work. Do not retain a request context after it ends.

## Transactions and concurrency

Assignment mutations and inverse sync operations use database transactions. Validation failures leave the prior set intact. Concurrent writers still follow the database's isolation and locking behavior, not an in-process global lock. Coordinate conflicting administrative edits at the application boundary when lost updates must be rejected.

## Deleting application models

Role and permission deletion cascades through package pivots. Polymorphic user IDs cannot have foreign keys to every application's model table, so deleting a user requires application-owned cleanup of that subject's assignments. Clear its roles and direct permissions in each relevant team as part of your deletion workflow.
