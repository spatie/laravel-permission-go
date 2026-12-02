---
title: Testing
weight: 3
---

Use a fresh `laraveltest.New` application per test, with this package installed, your database driver registered and `laraveltest.RefreshDatabase` enabled. Use the client's context for all writes and checks.

```go
client := laraveltest.New(t, laravel.Options{
    Drivers: []db.Driver{sqlite.Driver},
    Packages: []laravel.Package{permission.New()},
}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
registrar := permission.From(client.Context())
```

Exercise protected routes as a guest, an authorized subject and an unrelated subject. For teams, verify the same user cannot carry team A's permission into team B. Test replacement models through actual persistence and returned values, not only constructor configuration.

Run `go test -race ./...`, `go vet ./...`, `go mod tidy -diff` and `go mod verify`. No cache invalidation is needed between tests. Normal event listeners run after commit, so use Laravel's event fake or an at-dispatch listener when a rolled-back test transaction must inspect dispatch.
