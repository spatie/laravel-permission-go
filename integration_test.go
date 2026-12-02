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
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

func (account) TableName() string { return "accounts" }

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
	ability := r.Ability(ctx, func(a *account) p.Subject { return p.Subject{Type: "accounts", ID: fmt.Sprint(a.ID)} }, p.Name("edit"))
	check(t, auth.AuthorizeFor(&a, ability))
	if err := auth.AuthorizeFor(&c, ability); err == nil {
		t.Fatal("expected denial")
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
	u := must(r.User(p.Subject{Type: "accounts", ID: "user-uuid"}))
	check(t, u.AssignRole(ctx, p.FromModel(role)))
	assertBool(t, true)(u.HasPermissionTo(ctx, p.Name("edit")))
	roles := must(u.Roles(ctx))
	permissions := must(u.AllPermissions(ctx))
	if len(roles) != 1 || roles[0].Marker != "factory" || len(permissions) != 1 || permissions[0].Marker != "visible" {
		t.Fatalf("%v %v", roles, permissions)
	}
	_, err := model.Query[customPermission]().Where("id", "=", grant.ID).Update(ctx, db.Values{"marker": "hidden"})
	check(t, err)
	_, err = u.HasPermissionTo(ctx, p.Name("edit"))
	if !errors.Is(err, p.ErrNotFound) {
		t.Fatal(err)
	}
}
