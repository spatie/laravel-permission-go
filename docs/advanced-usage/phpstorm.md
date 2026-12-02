---
title: Editor support
weight: 10
---

Use a Go-aware editor such as GoLand or gopls. Exported model and registrar types are available to ordinary Go tooling. Generic replacement models preserve their concrete return types without generated PHPDoc or IDE helper stubs.

Run `go doc github.com/spatie/laravel-permission-go` for the exported API. `go vet ./...` and the compiler check your model contracts and typed policies.
