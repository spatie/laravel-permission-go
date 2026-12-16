package permission_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	p "github.com/spatie/laravel-permission-go"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"
)

type account struct {
	ID          int64          `json:"id"`
	Email       string         `json:"email"`
	Roles       []p.Role       `json:"roles,omitzero" model:"morph_to_many,name=model,table=model_has_roles,related_column=role_id"`
	Permissions []p.Permission `json:"permissions,omitzero" model:"morph_to_many,name=model,table=model_has_permissions,related_column=permission_id"`
}

func (account) TableName() string       { return "accounts" }
func (account) MorphName() string       { return "accounts" }
func (account) RouteKeyName() string    { return "email" }
func (account) PermissionGuard() string { return "web" }

func TestOneCallGrantsKeepGuardsTeamsAndAuthorizationSemantics(t *testing.T) {
	client := newApp(t, func(c *p.Config) {
		c.Teams = true
		c.DefaultGuard = "api"
		c.Before = func(context.Context, p.Subject, p.Ref) (bool, bool, error) {
			return true, true, nil
		}
	})
	base := client.Context()
	a, b := p.WithTeam(base, "a"), p.WithTeam(base, "b")
	r := p.From(base)
	role := must(r.CreateGlobalRole(base, "writer", "web"))
	edit := must(r.CreatePermission(base, "edit", "web"))
	must(r.CreatePermission(base, "edit", "api"))
	check(t, r.GivePermissionToRole(base, p.FromModel(role), "web", p.FromModel(edit)))
	user := account{ID: 42, Email: "not-the-primary-key@example.com"}
	check(t, p.AssignRole(a, &user, p.Name("writer")))
	assertBool(t, true)(p.HasRole(a, &user, p.Name("writer")))
	assertBool(t, false)(p.HasRole(b, &user, p.Name("writer")))
	assertBool(t, true)(p.HasPermissionTo(a, &user, p.Name("edit")))
	assertBool(t, false)(p.HasPermissionTo(b, &user, p.Name("edit")))
	assertBool(t, true)(p.CheckPermissionTo(a, &user, p.Name("edit")))
	assertBool(t, false)(p.CheckPermissionTo(a, &user, p.Name("missing")))
	assertBool(t, true)(p.Can(b, &user, p.Name("missing")))
	if _, err := p.HasPermissionTo(a, &user, p.Name("missing")); !errors.Is(err, p.ErrNotFound) {
		t.Fatalf("unknown permission: %v", err)
	}
	client.AssertDatabaseHas("model_has_roles", db.Values{"model_type": "accounts", "model_id": "42", "guard_name": "web", "team_id": "a"})
	for _, invalid := range []*account{nil, {}} {
		if err := p.AssignRole(a, invalid, p.Name("writer")); !errors.Is(err, p.ErrInvalid) {
			t.Fatalf("invalid assignment: %v", err)
		}
		for _, check := range []func(context.Context, *account, p.Ref) (bool, error){p.HasRole[account], p.HasPermissionTo[account], p.CheckPermissionTo[account], p.Can[account]} {
			if allowed, err := check(a, invalid, p.Name("edit")); allowed || !errors.Is(err, p.ErrInvalid) {
				t.Fatalf("invalid model check: %v %v", allowed, err)
			}
		}
	}
	canceled, cancel := context.WithCancel(a)
	cancel()
	if _, err := p.CheckPermissionTo(canceled, &user, p.Name("edit")); !errors.Is(err, context.Canceled) {
		t.Fatalf("I/O error swallowed: %v", err)
	}
}

func TestModelGrantsAndRelationshipsKeepTeamAndGuardScope(t *testing.T) {
	client := newApp(t, func(c *p.Config) { c.Teams = true })
	base := client.Context()
	r := p.From(base)
	a, b := p.WithTeam(base, "a"), p.WithTeam(base, "b")
	user := account{ID: 42, Email: "not-the-primary-key@example.com"}
	grants := must(p.For(base, &user))
	role := must(r.CreateGlobalRole(base, "writer", "web"))
	other := must(r.CreateRole(b, "other", "web"))
	edit := must(r.CreatePermission(base, "edit", "web"))
	apiEdit := must(r.CreatePermission(base, "edit", "api"))
	check(t, grants.AssignRole(a, p.FromModel(role)))
	check(t, grants.AssignRole(b, p.FromModel(role), p.FromModel(other)))
	check(t, grants.GivePermissionTo(a, p.FromModel(edit)))
	check(t, grants.GivePermissionTo(b, p.FromModel(edit)))
	api := must(p.For(base, &user, "api"))
	check(t, api.GivePermissionTo(a, p.FromModel(apiEdit)))
	check(t, model.LoadWhere(a, &user, "roles", grants.RoleScope(a)))
	check(t, model.LoadWhere(a, &user, "permissions", grants.DirectPermissionScope(a)))
	if len(user.Roles) != 1 || user.Roles[0].ID != role.ID {
		t.Fatalf("roles crossed teams or duplicated: %+v", user.Roles)
	}
	if len(user.Permissions) != 1 || user.Permissions[0].ID != edit.ID {
		t.Fatalf("permissions crossed guards or duplicated: %+v", user.Permissions)
	}
	otherTeam := must(model.Related[p.Role](&user, "roles").Scope(grants.RoleScope(b)).OrderBy("id").Get(b))
	if len(otherTeam) != 2 || otherTeam[1].ID != other.ID {
		t.Fatalf("other team roles: %+v", otherTeam)
	}
	second := account{ID: 77, Email: "second@example.com"}
	check(t, must(p.For(base, &second)).AssignRole(b, p.FromModel(other)))
	users := []account{user, second}
	check(t, model.LoadManyWhere(b, users, "roles", grants.RoleScope(b)))
	if len(users[0].Roles) != 2 || len(users[1].Roles) != 1 || users[1].Roles[0].ID != other.ID {
		t.Fatalf("eager loading lost per-model assignments: %+v", users)
	}
	client.AssertDatabaseHas("model_has_roles", db.Values{"model_type": "accounts", "model_id": "42"})
	if _, err := p.For(base, &account{}); !errors.Is(err, p.ErrInvalid) {
		t.Fatalf("unsaved model: %v", err)
	}
	if _, err := p.For[account](base, nil); !errors.Is(err, p.ErrInvalid) {
		t.Fatalf("nil model: %v", err)
	}
}

func TestAbilitiesUseInvocationContext(t *testing.T) {
	client := newApp(t, func(c *p.Config) { c.Teams = true })
	base := client.Context()
	north, south := p.WithTeam(base, "north"), p.WithTeam(base, "south")
	r := p.From(base)
	edit := must(r.CreatePermission(base, "edit", "web"))
	user := account{ID: 42}
	grants := must(p.For(north, &user))
	check(t, grants.GivePermissionTo(north, p.FromModel(edit)))
	ability := r.Ability(func(a *account) p.Subject {
		return p.Subject{Type: "accounts", ID: fmt.Sprint(a.ID), Guard: "web"}
	}, p.Name("edit"))
	check(t, auth.AuthorizeFor(north, &user, ability))
	if err := auth.AuthorizeFor(south, &user, ability); err == nil {
		t.Fatal("ability used a different team's permissions")
	}
	canceled, cancel := context.WithCancel(north)
	cancel()
	if err := auth.AuthorizeFor(canceled, &user, ability); !errors.Is(err, context.Canceled) {
		t.Fatalf("invocation cancellation lost: %v", err)
	}
}

func TestMiddlewarePoliciesScopesAndEvents(t *testing.T) {
	attached := 0
	gate := p.Authorize(func(r *web.Request) (*p.Subject, error) {
		id := r.Header.Get("X-Test-User")
		if id == "" {
			return nil, nil
		}
		return &p.Subject{Type: "accounts", ID: id}, nil
	})
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver}, Packages: []laravel.Package{p.New(func(c *p.Config) { c.Events = true; c.Teams = true })},
		Migrations: []db.Migration{{Name: "2026_12_02_000001_accounts", Run: func(ctx context.Context) error {
			return schema.Create(ctx, "accounts", func(b *schema.Blueprint) { b.ID(); b.String("email") })
		}}},
		Listeners: []laravel.Listener{laravel.ListenAtDispatch(func(_ context.Context, e p.RoleAttached) error { attached += len(e.IDs); return nil })},
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			h := web.Handler(func(*web.Request) *web.Response { return web.Text("allowed") })
			route.Get("/edit", h.Through(gate.Permissions(p.Name("edit"))))
			route.Get("/writer", h.Through(gate.Roles(p.Name("writer"))))
			route.Get("/either", h.Through(gate.RolesOrPermissions(p.Name("writer"), p.Name("edit"))))
		}},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	r := p.From(ctx)
	a, b, c := account{Email: "a@example.com"}, account{Email: "b@example.com"}, account{Email: "c@example.com"}
	for _, u := range []*account{&a, &b, &c} {
		check(t, model.Create(ctx, u))
	}
	role := must(r.CreateRole(ctx, "writer", ""))
	edit := must(r.CreatePermission(ctx, "edit", ""))
	check(t, r.GivePermissionToRole(ctx, p.FromModel(role), "", p.FromModel(edit)))
	check(t, r.AssignRoleToModels(ctx, p.FromModel(role), "", "accounts", fmt.Sprint(a.ID)))
	check(t, r.AssignPermissionToModels(ctx, p.FromModel(edit), "", "accounts", fmt.Sprint(b.ID)))
	if attached != 1 {
		t.Fatal(attached)
	}
	client.Get("/edit").AssertStatus(401)
	client.WithHeader("X-Test-User", fmt.Sprint(c.ID)).Get("/edit").AssertForbidden()
	client.WithHeader("X-Test-User", fmt.Sprint(a.ID)).Get("/edit").AssertOK().AssertSee("allowed")
	client.WithHeader("X-Test-User", fmt.Sprint(a.ID)).Get("/writer").AssertOK()
	client.WithHeader("X-Test-User", fmt.Sprint(b.ID)).Get("/either").AssertOK()
	for _, without := range []bool{false, true} {
		q := must(r.ScopePermission(ctx, model.Query[account](), "accounts", "id", "", without, p.Name("edit")))
		got := must(q.OrderBy("id").Get(ctx))
		if without {
			if len(got) != 1 || got[0].ID != c.ID {
				t.Fatal(got)
			}
		} else if len(got) != 2 || got[0].ID != a.ID || got[1].ID != b.ID {
			t.Fatal(got)
		}
	}
	ability := r.Ability(func(a *account) p.Subject { return p.Subject{Type: "accounts", ID: fmt.Sprint(a.ID)} }, p.Name("edit"))
	check(t, auth.AuthorizeFor(ctx, &a, ability))
	var denial *auth.Denial
	if err := auth.AuthorizeFor(ctx, &c, ability); !errors.As(err, &denial) {
		t.Fatalf("expected denial, got %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := auth.AuthorizeFor(canceled, &a, ability); !errors.Is(err, context.Canceled) {
		t.Fatalf("ability must use the call context: %v", err)
	}
	check(t, r.SyncRoleModels(ctx, p.FromModel(role), "", "accounts", fmt.Sprint(c.ID)))
	q := must(r.ScopeRole(ctx, model.Query[account](), "accounts", "id", "", false, p.FromModel(role)))
	filtered := must(q.Get(ctx))
	if len(filtered) != 1 || filtered[0].ID != c.ID {
		t.Fatal(filtered)
	}
	check(t, r.SyncPermissionModels(ctx, p.FromModel(edit), "", "accounts", fmt.Sprint(a.ID)))
	check(t, r.RemovePermissionFromModels(ctx, p.FromModel(edit), "", "accounts", fmt.Sprint(a.ID)))
	check(t, r.AssignPermissionToModels(ctx, p.FromModel(edit), "", "accounts", fmt.Sprint(b.ID)))
	assigned := must(r.AssignedToRole(ctx, p.FromModel(role), "", "accounts"))
	if len(assigned) != 1 || assigned[0].ID != fmt.Sprint(c.ID) {
		t.Fatal(assigned)
	}
	check(t, r.AssignRoleToModels(p.WithTeam(ctx, "north"), p.FromModel(role), "", "accounts", fmt.Sprint(a.ID)))
	check(t, r.AssignRoleToModels(p.WithTeam(ctx, "south"), p.FromModel(role), "", "accounts", fmt.Sprint(b.ID)))
	for _, without := range []bool{false, true} {
		q := must(r.ScopeTeam(ctx, model.Query[account](), "accounts", "id", "", without, "north"))
		got := must(q.OrderBy("id").Get(ctx))
		if without {
			if len(got) != 2 || got[0].ID != b.ID || got[1].ID != c.ID {
				t.Fatal(got)
			}
		} else if len(got) != 1 || got[0].ID != a.ID {
			t.Fatal(got)
		}
	}
	check(t, r.DeletePermission(ctx, p.FromModel(edit), ""))
	client.AssertDatabaseCount("model_has_permissions", 0)
	client.AssertDatabaseCount("role_has_permissions", 0)
}

type customRole struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Guard  string `json:"guard_name" db:"guard_name"`
	Team   string `json:"team_id" db:"team_id"`
	Marker string `json:"marker"`
}

func (customRole) TableName() string    { return "custom_roles" }
func (r customRole) GrantID() any       { return r.ID }
func (r customRole) GrantName() string  { return r.Name }
func (r customRole) GrantGuard() string { return r.Guard }
func (r customRole) GrantTeam() string  { return r.Team }

type customPermission struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Guard  string `json:"guard_name" db:"guard_name"`
	Marker string `json:"marker"`
}

func (customPermission) TableName() string    { return "custom_permissions" }
func (p customPermission) GrantID() any       { return p.ID }
func (p customPermission) GrantName() string  { return p.Name }
func (p customPermission) GrantGuard() string { return p.Guard }

type customAccount struct {
	ID          string             `json:"id"`
	Roles       []customRole       `json:"roles,omitzero" model:"morph_to_many,name=model,table=model_has_roles,related_column=role_id"`
	Permissions []customPermission `json:"permissions,omitzero" model:"morph_to_many,name=model,table=model_has_permissions,related_column=permission_id"`
}

func (customAccount) MorphName() string { return "accounts" }

func TestCustomModelsArePersistedQueriedAndReturned(t *testing.T) {
	models := p.Models[customRole, customPermission]{
		Roles: model.Query[customRole], Permissions: func() *model.Builder[customPermission] {
			return model.Query[customPermission]().Where("marker", "=", "visible")
		},
		CreateRole: func(ctx context.Context, name, guard, team string) (customRole, error) {
			r := customRole{ID: "role-uuid", Name: name, Guard: guard, Team: team, Marker: "factory"}
			err := model.Create(ctx, &r)
			return r, err
		},
		CreatePermission: func(ctx context.Context, name, guard string) (customPermission, error) {
			p := customPermission{ID: "permission-uuid", Name: name, Guard: guard, Marker: "visible"}
			err := model.Create(ctx, &p)
			return p, err
		},
	}
	pkg := p.WithModels(models, func(c *p.Config) {
		c.Tables.Roles = "custom_roles"
		c.Tables.Permissions = "custom_permissions"
		c.Migrate = func(ctx context.Context) error {
			for _, table := range []string{"custom_permissions", "custom_roles"} {
				if err := schema.Create(ctx, table, func(b *schema.Blueprint) {
					b.String("id").Primary()
					b.String("name")
					b.String("guard_name")
					b.String("marker")
					if table == "custom_roles" {
						b.String("team_id")
					}
				}); err != nil {
					return err
				}
			}
			for _, table := range []string{"model_has_roles", "model_has_permissions", "role_has_permissions"} {
				if err := schema.Create(ctx, table, func(b *schema.Blueprint) {
					keys := []string{}
					if table != "model_has_permissions" {
						b.String("role_id").References("custom_roles", "id").CascadeOnDelete()
						keys = append(keys, "role_id")
					}
					if table != "model_has_roles" {
						b.String("permission_id").References("custom_permissions", "id").CascadeOnDelete()
						keys = append(keys, "permission_id")
					}
					if table != "role_has_permissions" {
						for _, col := range []string{"model_type", "model_id", "guard_name", "team_id"} {
							b.String(col)
							keys = append(keys, col)
						}
					}
					b.Primary(keys...)
				}); err != nil {
					return err
				}
			}
			return nil
		}
	})
	client := laraveltest.New(t, laravel.Options{Drivers: []db.Driver{sqlite.Driver}, Packages: []laravel.Package{pkg}}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	r := p.FromModels[customRole, customPermission](ctx)
	role := must(r.CreateRole(ctx, "writer", ""))
	grant := must(r.CreatePermission(ctx, "edit", ""))
	check(t, r.GivePermissionToRole(ctx, p.FromModel(role), "", p.FromModel(grant)))
	account := customAccount{ID: "user-uuid"}
	u := must(r.For(&account))
	check(t, u.AssignRole(ctx, p.FromModel(role)))
	check(t, u.GivePermissionTo(ctx, p.FromModel(grant)))
	check(t, model.LoadWhere(ctx, &account, "roles", u.RoleScope(ctx)))
	check(t, model.LoadWhere(ctx, &account, "permissions", u.DirectPermissionScope(ctx)))
	if len(account.Roles) != 1 || account.Roles[0].Marker != "factory" || len(account.Permissions) != 1 {
		t.Fatalf("custom relationships: %+v", account)
	}
	assertBool(t, true)(u.HasPermissionTo(ctx, p.Name("edit")))
	roles := must(u.Roles(ctx))
	permissions := must(u.AllPermissions(ctx))
	if len(roles) != 1 || roles[0].Marker != "factory" || len(permissions) != 1 || permissions[0].Marker != "visible" {
		t.Fatalf("%v %v", roles, permissions)
	}
	_, err := model.Query[customPermission]().Where("id", "=", grant.ID).Update(ctx, db.Values{"marker": "hidden"})
	check(t, err)
	check(t, model.LoadWhere(ctx, &account, "permissions", u.DirectPermissionScope(ctx)))
	if len(account.Permissions) != 0 {
		t.Fatalf("custom visibility scope ignored: %+v", account.Permissions)
	}
	_, err = u.HasPermissionTo(ctx, p.Name("edit"))
	if !errors.Is(err, p.ErrNotFound) {
		t.Fatal(err)
	}
}
