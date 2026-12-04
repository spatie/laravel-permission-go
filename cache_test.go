package permission_test

import (
	"context"
	"errors"
	"testing"

	p "github.com/spatie/laravel-permission-go"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"
)

const phpCacheRow = "app-cache-" + p.PHPCacheKey

func phpCacheApp(t *testing.T) context.Context {
	t.Helper()
	pkg := p.New(p.ForgetCachedPermissions(p.ForgetPHPCache))
	ctx := laraveltest.New(t, laravel.Options{Drivers: []db.Driver{sqlite.Driver}, Packages: []laravel.Package{pkg}},
		laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:", "CACHE_STORE": "database", "CACHE_PREFIX": "app-cache-"}), laraveltest.RefreshDatabase).Context()
	check(t, schema.Create(ctx, "cache", func(b *schema.Blueprint) {
		b.String("key").Primary()
		b.Text("value")
		b.Integer("expiration")
	}))
	return ctx
}

func cachePHPPermissions(t *testing.T, ctx context.Context) {
	t.Helper()
	_, err := db.Table("cache").Where("key", "=", phpCacheRow).Delete(ctx)
	check(t, err)
	check(t, db.Table("cache").Insert(ctx, db.Values{"key": phpCacheRow, "value": `a:3:{s:5:"alias";a:0:{}s:11:"permissions";a:0:{}s:5:"roles";a:0:{}}`, "expiration": 4102444800}))
}

func phpCacheCached(t *testing.T, ctx context.Context) bool {
	t.Helper()
	return must(db.Table("cache").Where("key", "=", phpCacheRow).Exists(ctx))
}

func TestChangesForgetThePHPPermissionCache(t *testing.T) {
	ctx := phpCacheApp(t)
	r := p.From(ctx)
	u := must(r.User(p.Subject{Type: `App\Models\User`, ID: "1"}))
	var role p.Role
	var edit p.Permission
	for name, change := range map[string]func() error{
		"create permission": func() error {
			var err error
			edit, err = r.CreatePermission(ctx, "edit:article", "")
			return err
		},
		"create role": func() error {
			var err error
			role, err = r.CreateRole(ctx, "editor", "")
			return err
		},
	} {
		cachePHPPermissions(t, ctx)
		check(t, change())
		if phpCacheCached(t, ctx) {
			t.Fatalf("%s kept the PHP cache", name)
		}
	}
	for _, change := range []struct {
		name string
		run  func() error
	}{
		{"give permission to role", func() error { return r.GivePermissionToRole(ctx, p.FromModel(role), "", p.FromModel(edit)) }},
		{"assign role", func() error { return u.AssignRole(ctx, p.FromModel(role)) }},
		{"give permission", func() error { return u.GivePermissionTo(ctx, p.FromModel(edit)) }},
		{"sync roles", func() error { return u.SyncRoles(ctx) }},
		{"revoke permission", func() error { return u.RevokePermissionTo(ctx, p.FromModel(edit)) }},
		{"revoke permission from role", func() error { return r.RevokePermissionFromRole(ctx, p.FromModel(role), "", p.FromModel(edit)) }},
		{"delete role", func() error { return r.DeleteRole(ctx, p.FromModel(role), "") }},
		{"delete permission", func() error { return r.DeletePermission(ctx, p.FromModel(edit), "") }},
	} {
		cachePHPPermissions(t, ctx)
		check(t, change.run())
		if phpCacheCached(t, ctx) {
			t.Fatalf("%s kept the PHP cache", change.name)
		}
	}
	writer := must(r.CreateRole(ctx, "writer", ""))
	check(t, u.AssignRole(ctx, p.FromModel(writer)))
	cachePHPPermissions(t, ctx)
	check(t, u.AssignRole(ctx, p.FromModel(writer)))
	if !phpCacheCached(t, ctx) {
		t.Fatal("an assignment that changed nothing forgot the PHP cache")
	}
	failed := errors.New("rolled back")
	err := db.Transaction(ctx, func(ctx context.Context) error {
		check(t, u.RemoveRole(ctx, p.FromModel(writer)))
		return failed
	})
	if !errors.Is(err, failed) || !phpCacheCached(t, ctx) {
		t.Fatalf("a rolled back change forgot the PHP cache: %v", err)
	}
	assertBool(t, true)(u.HasRole(ctx, p.FromModel(writer)))
}

func TestCachedPermissionsAreForgottenThroughTheConfiguredFunction(t *testing.T) {
	forgotten := 0
	client := newApp(t, p.ForgetCachedPermissions(func(context.Context) error {
		forgotten++
		return nil
	}))
	ctx := client.Context()
	r := p.From(ctx)
	role := must(r.CreateRole(ctx, "writer", ""))
	u := must(r.User(p.Subject{Type: "users", ID: "1"}))
	check(t, u.AssignRole(ctx, p.FromModel(role)))
	if forgotten != 2 {
		t.Fatalf("forgotten %d times, want 2", forgotten)
	}
	failed := errors.New("rolled back")
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		check(t, u.RemoveRole(ctx, p.FromModel(role)))
		return failed
	}); !errors.Is(err, failed) || forgotten != 2 {
		t.Fatalf("forgotten %d times before the change committed: %v", forgotten, err)
	}
	failing := errors.New("cache down")
	client = newApp(t, p.ForgetCachedPermissions(func(context.Context) error { return failing }))
	if _, err := p.From(client.Context()).CreateRole(client.Context(), "writer", ""); !errors.Is(err, failing) {
		t.Fatalf("cache failure hidden: %v", err)
	}
}
