---
title: Timestamps
weight: 8
---

The default role and permission structs omit timestamps. Assignment pivots also omit them. If your application needs timestamps, define custom role and permission models with `CreatedAt` and `UpdatedAt` fields, supply matching migrations, and create them with Laravel's `model.Create` API.

Use the operation context so framework-controlled time and transaction scope apply. Extra pivot columns and their write policy require an application-owned extension rather than silently adding columns the package never updates.
