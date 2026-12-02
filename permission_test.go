package permission_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	p "github.com/spatie/laravel-permission-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
)

func newApp(t testing.TB, configure ...func(*p.Config)) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Drivers: []db.Driver{sqlite.Driver}, Packages: []laravel.Package{p.New(configure...)}},
		laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
}
func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
func check(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func assertBool(t testing.TB, want bool) func(bool, error) {
	t.Helper()
	return func(got bool, err error) {
		t.Helper()
		if err != nil || got != want {
			t.Fatalf("got %v, %v, want %v", got, err, want)
		}
	}
}

func TestPersistentAssignmentsAndAtomicSync(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	r := p.From(ctx)
	role := must(r.CreateRole(ctx, "writer", "web"))
	edit := must(r.CreatePermission(ctx, "edit articles", "web"))
	read := must(r.CreatePermission(ctx, "read articles", "web"))
	check(t, r.GivePermissionToRole(ctx, p.FromModel(role), "web", p.FromModel(edit)))
	u := must(r.User(p.Subject{Type: "users", ID: "42"}))
	check(t, u.AssignRole(ctx, p.Name("writer"), p.Name("writer")))
	check(t, u.GivePermissionTo(ctx, p.FromModel(read), p.FromModel(edit)))
	assertBool(t, true)(u.HasPermissionTo(ctx, p.Name("edit articles")))
	assertBool(t, true)(u.HasExactRoles(ctx, p.FromModel(role), p.FromModel(role)))
	assertBool(t, false)(u.HasAllRoles(ctx, p.FromModel(role), p.Name("missing")))
	assertBool(t, true)(u.HasAnyPermission(ctx, p.Name("missing"), p.FromModel(edit)))
	assertBool(t, false)(u.HasAllPermissions(ctx, p.FromModel(edit), p.Name("missing")))
	assertBool(t, true)(r.RoleHasPermission(ctx, p.FromModel(role), "", p.FromModel(edit)))
	assertBool(t, true)(u.HasAllDirectPermissions(ctx, p.FromModel(read), p.FromModel(edit)))
	if names := must(u.RoleNames(ctx)); len(names) != 1 || names[0] != "writer" {
		t.Fatal(names)
	}
	if names := must(u.PermissionNames(ctx)); len(names) != 2 {
		t.Fatal(names)
	}
	all := must(u.AllPermissions(ctx))
	if len(all) != 2 {
		t.Fatalf("deduplicated permissions: %v", all)
	}
	check(t, u.RevokePermissionTo(ctx, p.FromModel(edit)))
	assertBool(t, false)(u.HasDirectPermission(ctx, p.FromModel(edit)))
	assertBool(t, false)(u.HasAllDirectPermissions(ctx, p.FromModel(read), p.FromModel(edit)))
	assertBool(t, true)(u.HasAnyDirectPermission(ctx, p.FromModel(edit), p.FromModel(read)))
	assertBool(t, true)(u.HasPermissionTo(ctx, p.FromModel(edit)))
	if err := u.SyncRoles(ctx, p.Name("missing")); !errors.Is(err, p.ErrNotFound) {
		t.Fatal(err)
	}
	assertBool(t, true)(u.HasRole(ctx, p.FromModel(role)))
	second := must(r.CreateRole(ctx, "reviewer", ""))
	check(t, u.SyncRoles(ctx, p.FromModel(role), p.FromModel(second)))
	check(t, u.SyncRoles(ctx, p.FromModel(second)))
	assertBool(t, false)(u.HasRole(ctx, p.FromModel(role)))
	assertBool(t, true)(u.HasExactRoles(ctx, p.FromModel(second)))
	check(t, u.SyncRoles(ctx))
	assertBool(t, false)(u.HasPermissionTo(ctx, p.FromModel(edit)))
	assertBool(t, true)(u.HasPermissionTo(ctx, p.FromModel(read)))
	check(t, u.SyncPermissions(ctx, p.FromModel(read), p.FromModel(edit)))
	check(t, u.SyncPermissions(ctx, p.FromModel(edit)))
	assertBool(t, false)(u.HasDirectPermission(ctx, p.FromModel(read)))
	assertBool(t, true)(u.HasDirectPermission(ctx, p.FromModel(edit)))
	check(t, u.SyncPermissions(ctx))
	assertBool(t, false)(u.HasPermissionTo(ctx, p.FromModel(read)))
	_, err := u.HasPermissionTo(ctx, p.Name("unknown"))
	if !errors.Is(err, p.ErrNotFound) {
		t.Fatal(err)
	}
	assertBool(t, false)(u.CheckPermissionTo(ctx, p.Name("unknown")))
}

func TestTeamsGuardsAndMorphTypesAreIsolated(t *testing.T) {
	c := newApp(t, func(c *p.Config) { c.Teams = true })
	base := c.Context()
	r := p.From(base)
	a, b := p.WithTeam(base, "a"), p.WithTeam(base, "b")
	ra := must(r.CreateRole(a, "writer", "web"))
	rb := must(r.CreateRole(b, "writer", "web"))
	global := must(r.CreateGlobalRole(base, "owner", "web"))
	edit := must(r.CreatePermission(base, "edit", "web"))
	api := must(r.CreatePermission(base, "edit", "api"))
	check(t, r.GivePermissionToRole(a, p.FromModel(ra), "web", p.FromModel(edit)))
	u := must(r.User(p.Subject{Type: "users", ID: "7"}))
	other := must(r.User(p.Subject{Type: "clients", ID: "7"}))
	apiUser := must(r.User(p.Subject{Type: "users", ID: "7", Guard: "api"}))
	check(t, u.AssignRole(a, p.FromModel(ra), p.FromModel(global)))
	check(t, u.AssignRole(b, p.FromModel(rb)))
	check(t, apiUser.GivePermissionTo(a, p.FromModel(api)))
	assertBool(t, true)(u.HasPermissionTo(a, p.FromModel(edit)))
	assertBool(t, false)(u.HasPermissionTo(b, p.FromModel(edit)))
	assertBool(t, false)(other.HasPermissionTo(a, p.FromModel(edit)))
	assertBool(t, false)(u.HasRole(b, p.FromModel(global)))
	if err := u.GivePermissionTo(a, p.FromModel(api)); !errors.Is(err, p.ErrGuardMismatch) {
		t.Fatal(err)
	}
	check(t, u.SyncRoles(b))
	assertBool(t, true)(u.HasRole(a, p.FromModel(ra)))
	assertBool(t, true)(apiUser.HasPermissionTo(a, p.FromModel(api)))
	teams := must(u.TeamIDs(base))
	if len(teams) != 1 || teams[0] != "a" {
		t.Fatal(teams)
	}
	if err := u.AssignRole(b, p.FromModel(ra)); !errors.Is(err, p.ErrNotFound) {
		t.Fatal(err)
	}
	check(t, r.RevokePermissionFromRole(a, p.FromModel(ra), "web", p.FromModel(edit)))
	assertBool(t, false)(u.HasPermissionTo(a, p.FromModel(edit)))
	check(t, r.SyncRolePermissions(a, p.FromModel(ra), "web", p.FromModel(edit)))
	assertBool(t, true)(u.HasPermissionTo(a, p.FromModel(edit)))
	check(t, r.DeleteRole(a, p.FromModel(ra), "web"))
	assertBool(t, false)(u.HasRole(a, p.FromModel(ra)))
}

func TestWildcardBoundariesAndReplacement(t *testing.T) {
	for _, tt := range []struct {
		assigned, requested string
		want                bool
	}{
		{"posts", "posts.edit.4", true}, {"posts.*", "posts", false}, {"posts.edit", "posts.*", false},
		{"posts,users.create,view.1,4,6", "users.view.4", true}, {"posts,users.create,view.1,4,6", "users.view.5", false},
		{"posts.create", "post.create", false}, {"posts.*", "posts.create", true},
	} {
		ok, err := (p.WildcardPermission{}).Implies(tt.assigned, tt.requested)
		assertBool(t, tt.want)(ok, err)
	}
	c := newApp(t, func(c *p.Config) { c.Wildcard = true })
	ctx := c.Context()
	r := p.From(ctx)
	_, err := r.CreatePermission(ctx, "posts..edit", "")
	if !errors.Is(err, p.ErrWildcard) {
		t.Fatal(err)
	}
	grant := must(r.CreatePermission(ctx, "posts.*", ""))
	u := must(r.User(p.Subject{Type: "users", ID: "x"}))
	check(t, u.GivePermissionTo(ctx, p.FromModel(grant)))
	assertBool(t, true)(u.HasPermissionTo(ctx, p.Name("posts.unstored")))
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = u.HasPermissionTo(cancelled, p.Name("posts.edit"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}

type slashMatcher struct{}

func (slashMatcher) Validate(string) error { return nil }
func (slashMatcher) Implies(assigned, requested string) (bool, error) {
	return assigned+"/read" == requested, nil
}

func TestConfigurationAndIdentityBoundaries(t *testing.T) {
	pkg := p.New()
	for _, guard := range []string{"web", "api"} {
		client := laraveltest.New(t, laravel.Options{Drivers: []db.Driver{sqlite.Driver}, Packages: []laravel.Package{pkg}}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:", "PERMISSION_GUARD": guard}), laraveltest.RefreshDatabase)
		r := p.From(client.Context())
		seed := must(r.CreatePermission(client.Context(), "seed", ""))
		permission := must(r.CreatePermission(client.Context(), "1", ""))
		if permission.GuardName != guard {
			t.Fatal(permission)
		}
		byName := must(r.FindPermission(client.Context(), p.Name("1"), ""))
		byID := must(r.FindPermission(client.Context(), p.ID(seed.ID), ""))
		if byName.ID != permission.ID || byID.Name != "seed" {
			t.Fatalf("numeric name and ID confused: %v %v", byName, byID)
		}
	}
	_, err := laravel.New(laravel.Options{Config: laraveltest.Config(), Env: config.NewEnv(map[string]string{"PERMISSION_TEAMS": "wrong"}), Packages: []laravel.Package{p.New()}})
	if err == nil {
		t.Fatal("expected invalid environment to stop startup")
	}
	client := newApp(t, func(c *p.Config) {
		c.Wildcard = true
		c.Matcher = slashMatcher{}
		c.Before = func(_ context.Context, s p.Subject, _ p.Ref) (bool, bool, error) { return s.ID == "admin", true, nil }
	})
	ctx := client.Context()
	r := p.From(ctx)
	permission := must(r.CreatePermission(ctx, "posts", ""))
	role := must(r.CreateRole(ctx, "writer", ""))
	u := must(r.User(p.Subject{Type: "accounts", ID: "a"}))
	admin := must(r.User(p.Subject{Type: "accounts", ID: "admin"}))
	check(t, u.GivePermissionTo(ctx, p.FromModel(permission)))
	assertBool(t, true)(u.HasPermissionTo(ctx, p.Name("posts/read")))
	assertBool(t, false)(u.HasPermissionTo(ctx, p.Name("posts.write")))
	assertBool(t, true)(admin.Can(ctx, p.Name("unknown")))
	assertBool(t, false)(admin.HasPermissionTo(ctx, p.Name("unknown")))
	if err := u.AssignRole(ctx, p.FromModel(permission)); !errors.Is(err, p.ErrInvalid) {
		t.Fatal(err)
	}
	if err := u.GivePermissionTo(ctx, p.FromModel(role)); !errors.Is(err, p.ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := r.CreateRole(ctx, "writer", ""); !errors.Is(err, p.ErrAlreadyExists) {
		t.Fatal(err)
	}
}

func TestConsoleCommands(t *testing.T) {
	c := newApp(t)
	c.Command(`permission:create-permission "edit articles"`).AssertSuccessful().AssertOutputContains("edit articles")
	c.Command(`permission:create-role --permissions="edit articles|read articles" writer`).AssertSuccessful()
	c.Command(`permission:show`).AssertSuccessful().AssertOutputContains("writer").AssertOutputContains("read articles")
	r := p.From(c.Context())
	all := must(r.RolePermissions(c.Context(), p.Name("writer"), ""))
	if len(all) != 2 {
		t.Fatal(all)
	}
}

func ExampleWildcardPermission_Implies() {
	allowed, err := (p.WildcardPermission{}).Implies("posts,users.create,view.1,4,6", "users.view.4")
	if err != nil {
		panic(err)
	}
	fmt.Println(allowed)
	// Output: true
}
