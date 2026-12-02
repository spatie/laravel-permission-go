---
title: Performance tips
weight: 3
---

The default migration indexes subject type, ID, guard and team on both assignment pivots. Foreign keys and unique constraints prevent duplicate grants.

Checks query current database state instead of maintaining a permission cache. For a page displaying many abilities for the same subject, load `AllPermissions` once for presentation rather than making an authorization query per cell. Still authorize the mutation endpoint independently.

Native query scopes materialize matching subject IDs before applying them to the application's model builder. This handles string polymorphic IDs with integer or custom model keys without cross-type SQL subqueries. For very large populations, write an application-specific join using your known model key type and inspect its query plan.
