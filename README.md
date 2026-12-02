# Associate users with roles and permissions in Laravel Go applications

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-permission-go?style=flat-square)](https://github.com/spatie/laravel-permission-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-permission-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-permission-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-permission-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-permission-go)

Manage roles and permissions in your database. Assign permissions directly or through roles, with guard namespaces, team scopes, middleware and typed policies.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-permission-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-permission-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-permission-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-permission-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ permission.New() },
    }
}
```

Run `go run . migrate` in your application to create the package tables. `go get` alone does not activate the package.

## Usage

```go
registrar := permission.From(ctx)
role, err := registrar.CreateRole(ctx, "writer", "web")
if err != nil {
    return err
}
edit, err := registrar.CreatePermission(ctx, "edit articles", "web")
if err != nil {
    return err
}
if err := registrar.GivePermissionToRole(ctx, permission.FromModel(role), "web", permission.FromModel(edit)); err != nil {
    return err
}
user, err := registrar.User(permission.Subject{Type: "users", ID: "42", Guard: "web"})
if err != nil {
    return err
}
if err := user.AssignRole(ctx, permission.FromModel(role)); err != nil {
    return err
}
allowed, err := user.HasPermissionTo(ctx, permission.Name("edit articles"))
```

Pass the request or job context to every operation. Derive subjects from your authenticated model. A `Subject` does not authenticate anyone. Use `WithTeam(ctx, teamID)` for request-local team scope. `WithModels` replaces the actual ORM types, query scopes and factories used throughout the package.

Unlike the PHP package, this port reads current database grants instead of caching model relations. There are no global team IDs, PHP traits, automatic Gate registration, Blade directives or Passport integration. Typed Laravel policies and explicit authentication resolvers take their place. See [port differences](docs/upgrading.md) before migrating an application.

See the [documentation](https://spatie.be/docs/laravel-permission-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-permission-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
