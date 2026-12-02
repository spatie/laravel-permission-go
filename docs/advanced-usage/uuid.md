---
title: UUID and ULID keys
weight: 9
---

User model keys are represented as strings in `Subject.ID`, so UUID or ULID users work without changing the default schema.

Role and permission keys default to `int64`. To replace them, define native structs implementing the model contracts, create their keys in your factories and register them with `WithModels`. Supply `Config.Migrate` with matching key and pivot column types and foreign keys. Do not leave integer pivot columns pointing at text or UUID primary keys.

`GrantID` returns the real database key. `ID` and `FromModel` bind it without guessing whether a numeric string was meant as a name. The custom-model integration test persists string grant keys and uses them through role assignment and permission checks.
