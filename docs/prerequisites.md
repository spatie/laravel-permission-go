---
title: Prerequisites
weight: 3
---

## Laravel version compatibility

This package requires Go 1.27 and `go.laravel.com v0.4.0` or newer. It is a Laravel Go package, not a binding to PHP Laravel or Goravel.

## User models

Any authenticated model can be represented by `permission.Subject{Type: "users", ID: "42", Guard: "web"}`. Choose a stable morph alias for `Type`. IDs are stored as strings, so user UUIDs need no schema changes. Authentication and checking team membership remain the application's responsibility.

## Database support

Register your application's Laravel database driver. Tests exercise actual SQLite persistence. The schema uses Laravel's database-neutral builder and cascading foreign keys, but PostgreSQL, MySQL and MariaDB servers have not been exercised by this package's suite.

The default limits are 191 characters for names and model IDs, 100 for morph aliases, and 64 for guards and teams. These keep compound indexes within modern InnoDB limits. Customize the migration and enforce corresponding application validation when changing these limits.
