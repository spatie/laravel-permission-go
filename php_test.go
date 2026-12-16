package permission_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	p "github.com/spatie/laravel-permission-go"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

const phpModelType = `App\Models\User`

type phpUser struct {
	ID    int64       `json:"id"`
	Name  string      `json:"name"`
	Roles []p.PHPRole `json:"roles,omitzero" model:"morph_to_many,name=model,table=model_has_roles,related_column=role_id"`
}

func (phpUser) TableName() string { return "users" }
func (phpUser) MorphName() string { return phpModelType }

type phpView struct {
	Team        string          `json:"team"`
	User        string          `json:"user"`
	Roles       []string        `json:"roles"`
	Permissions []string        `json:"permissions"`
	Checks      map[string]bool `json:"checks"`
}

type phpVariant struct {
	name  string
	teams bool
}

var phpVariants = []phpVariant{{"no-teams", false}, {"teams", true}}

func phpTablesApp(t *testing.T, databaseURL string, teams, migrate bool, configure ...func(*p.Config)) context.Context {
	t.Helper()
	pkg := p.WithModels(p.PHPModels(), p.PHPTables, func(c *p.Config) {
		c.Teams = teams
		if !migrate {
			c.Migrate = func(context.Context) error { return nil }
		}
		for _, option := range configure {
			option(c)
		}
	})
	with := []laraveltest.Option{laraveltest.Env(map[string]string{"DATABASE_URL": databaseURL, "CACHE_STORE": "database", "CACHE_PREFIX": "app-cache-"})}
	if migrate {
		with = append(with, laraveltest.RefreshDatabase)
	}
	return laraveltest.New(t, laravel.Options{Drivers: []db.Driver{sqlite.Driver}, Packages: []laravel.Package{pkg}}, with...).Context()
}

func loadPHPFixture(t *testing.T, ctx context.Context, name string, definitions bool) {
	t.Helper()
	sql, err := os.ReadFile(filepath.Join("testdata", "php", name+".sql"))
	check(t, err)
	for _, statement := range strings.Split(strings.TrimSpace(string(sql)), ";\n") {
		if !definitions && !strings.HasPrefix(statement, "INSERT") {
			continue
		}
		_, err := db.Exec(ctx, statement)
		check(t, err)
	}
}

func readPHPView(t *testing.T, data []byte) []phpView {
	t.Helper()
	var view []phpView
	check(t, json.Unmarshal(data, &view))
	return view
}

func goView(t *testing.T, ctx context.Context, teams bool) []phpView {
	t.Helper()
	r := p.FromModels[p.PHPRole, p.PHPPermission](ctx)
	names := must(db.Table("permissions").Where("guard_name", "=", "web").OrderBy("id").Pluck[string](ctx, "name"))
	scopes := []string{""}
	if teams {
		scopes = []string{"1", "2"}
	}
	view := []phpView{}
	for _, team := range scopes {
		ctx := p.WithTeam(ctx, team)
		for _, id := range []string{"1", "2", "3", "4"} {
			u := must(r.User(p.Subject{Type: phpModelType, ID: id}))
			roles := must(u.RoleNames(ctx))
			permissions := must(u.PermissionNames(ctx))
			slices.Sort(roles)
			slices.Sort(permissions)
			checks := map[string]bool{}
			for _, name := range names {
				checks[name] = must(u.CheckPermissionTo(ctx, p.Name(name)))
			}
			view = append(view, phpView{Team: team, User: id, Roles: roles, Permissions: permissions, Checks: checks})
		}
	}
	data, err := json.Marshal(view)
	check(t, err)
	return readPHPView(t, data)
}

func assertSameView(t *testing.T, got, want []phpView) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		gotJSON, _ := json.MarshalIndent(got, "", "  ")
		wantJSON, _ := json.MarshalIndent(want, "", "  ")
		t.Fatalf("Go reads:\n%s\nPHP reads:\n%s", gotJSON, wantJSON)
	}
}

func phpWrites(t *testing.T, ctx context.Context, teams bool) {
	t.Helper()
	r := p.FromModels[p.PHPRole, p.PHPPermission](ctx)
	user := func(id string) *p.User[p.PHPRole, p.PHPPermission] {
		return must(r.User(p.Subject{Type: phpModelType, ID: id}))
	}
	if !teams {
		check(t, user("4").AssignRole(ctx, p.Name("editor")))
		check(t, user("1").GivePermissionTo(ctx, p.Name("publish:article")))
		check(t, user("2").RevokePermissionTo(ctx, p.Name("delete:article")))
		check(t, user("1").SyncRoles(ctx, p.Name("admin"), p.Name("support")))
		check(t, r.GivePermissionToRole(ctx, p.Name("support"), "", p.Name("publish:article")))
		check(t, r.RevokePermissionFromRole(ctx, p.Name("editor"), "", p.Name("update:article")))
		reviewer := must(r.CreateRole(ctx, "reviewer", ""))
		check(t, r.GivePermissionToRole(ctx, p.FromModel(reviewer), "", p.Name("view_any:article")))
		check(t, user("3").AssignRole(ctx, p.Name("reviewer")))
		must(r.CreatePermission(ctx, "archive:article", ""))
		check(t, user("3").GivePermissionTo(ctx, p.Name("archive:article")))
		return
	}
	one, two := p.WithTeam(ctx, "1"), p.WithTeam(ctx, "2")
	check(t, user("4").AssignRole(one, p.Name("admin")))
	reviewer := must(r.CreateRole(two, "reviewer", ""))
	check(t, r.GivePermissionToRole(two, p.FromModel(reviewer), "", p.Name("publish:article")))
	check(t, user("3").AssignRole(two, p.Name("reviewer")))
	check(t, user("2").SyncRoles(one))
	check(t, user("2").GivePermissionTo(one, p.Name("delete:article")))
	auditor := must(r.CreateGlobalRole(ctx, "auditor", ""))
	check(t, r.GivePermissionToRole(ctx, p.FromModel(auditor), "", p.Name("view:article")))
	check(t, user("1").AssignRole(two, p.Name("auditor")))
}

func assertPHPRows(t *testing.T, ctx context.Context, teams bool) {
	t.Helper()
	reviewer := must(model.Query[p.PHPRole]().Where("name", "=", "reviewer").First(ctx))
	if reviewer.CreatedAt == nil || reviewer.UpdatedAt == nil {
		t.Fatalf("role timestamps not written: %+v", reviewer)
	}
	assigned := db.Table("model_has_roles").Where("role_id", "=", reviewer.ID).Where("model_type", "=", phpModelType).Where("model_id", "=", 3)
	if teams {
		assigned = assigned.Where("team_id", "=", 2)
		team := must(db.Table("roles").Where("id", "=", reviewer.ID).Value[int64](ctx, "team_id"))
		global := must(db.Table("roles").Where("name", "=", "auditor").Where("team_id", "=", nil).Exists(ctx))
		if team != 2 || !global {
			t.Fatalf("role teams: %d %v", team, global)
		}
	}
	if !must(assigned.Exists(ctx)) {
		t.Fatal("role assignment not stored as PHP stores it")
	}
}

func TestPHPTablesReadAndWriteAsPHPDoes(t *testing.T) {
	for _, variant := range phpVariants {
		t.Run(variant.name, func(t *testing.T) {
			ctx := phpTablesApp(t, "sqlite::memory:", variant.teams, false)
			loadPHPFixture(t, ctx, variant.name, true)
			before := must(os.ReadFile(filepath.Join("testdata", "php", variant.name+".json")))
			assertSameView(t, goView(t, ctx, variant.teams), readPHPView(t, before))
			phpWrites(t, ctx, variant.teams)
			assertPHPRows(t, ctx, variant.teams)
			after := must(os.ReadFile(filepath.Join("testdata", "php", variant.name+"-after-go.json")))
			assertSameView(t, goView(t, ctx, variant.teams), readPHPView(t, after))
		})
	}
}

func TestPHPTablesMigrationCreatesPHPSchema(t *testing.T) {
	for _, variant := range phpVariants {
		t.Run(variant.name, func(t *testing.T) {
			ctx := phpTablesApp(t, "sqlite::memory:", variant.teams, true)
			for table, columns := range map[string][]string{
				"roles":                 {"id", "name", "guard_name", "created_at", "updated_at"},
				"permissions":           {"id", "name", "guard_name", "created_at", "updated_at"},
				"model_has_roles":       {"role_id", "model_type", "model_id"},
				"model_has_permissions": {"permission_id", "model_type", "model_id"},
				"role_has_permissions":  {"permission_id", "role_id"},
			} {
				if variant.teams && table != "permissions" && table != "role_has_permissions" {
					columns = append(columns, "team_id")
				}
				got := []string{}
				for _, column := range must(schema.Columns(ctx, table)) {
					got = append(got, column.Name)
				}
				slices.Sort(got)
				slices.Sort(columns)
				if !slices.Equal(got, columns) {
					t.Fatalf("%s columns: %v, want %v", table, got, columns)
				}
			}
			loadPHPFixture(t, ctx, variant.name, false)
			before := must(os.ReadFile(filepath.Join("testdata", "php", variant.name+".json")))
			assertSameView(t, goView(t, ctx, variant.teams), readPHPView(t, before))
		})
	}
}

func TestPHPTablesRelationshipScopesAndConfiguration(t *testing.T) {
	for _, variant := range phpVariants {
		t.Run(variant.name, func(t *testing.T) {
			ctx := phpTablesApp(t, "sqlite::memory:", variant.teams, false)
			loadPHPFixture(t, ctx, variant.name, true)
			check(t, schema.Create(ctx, "users", func(b *schema.Blueprint) {
				b.BigIncrements("id")
				b.String("name")
			}))
			user := phpUser{ID: 2, Name: "second"}
			check(t, model.Create(ctx, &user))
			r := p.FromModels[p.PHPRole, p.PHPPermission](ctx)
			u := must(r.For(&user))
			wantTeams := []string{}
			roles := map[string]string{"": "editor"}
			if variant.teams {
				wantTeams = []string{"1", "2"}
				roles = map[string]string{"1": "editor", "2": "admin"}
			}
			if got := must(u.TeamIDs(ctx)); !slices.Equal(got, wantTeams) {
				t.Fatalf("teams: %v, want %v", got, wantTeams)
			}
			for team, want := range roles {
				ctx := p.WithTeam(ctx, team)
				check(t, model.LoadWhere(ctx, &user, "roles", u.RoleScope(ctx)))
				if len(user.Roles) != 1 || user.Roles[0].Name != want {
					t.Fatalf("team %s roles: %+v", team, user.Roles)
				}
			}
			for _, without := range []bool{false, true} {
				query := must(r.ScopeTeam(ctx, model.Query[phpUser](), phpModelType, "id", "", without, "1"))
				got := must(query.Get(ctx))
				want := 0
				if variant.teams != without {
					want = 1
				}
				if len(got) != want || want == 1 && got[0].ID != user.ID {
					t.Fatalf("team scope without=%v: %+v, want %d users", without, got, want)
				}
			}
		})
	}
	_, err := laravel.New(laravel.Options{Config: laraveltest.Config(), Packages: []laravel.Package{p.New(p.PHPTables)}})
	if !errors.Is(err, p.ErrInvalid) {
		t.Fatalf("PHP tables with the Go role model: %v", err)
	}
}

func runPHP(t *testing.T, args ...string) []byte {
	t.Helper()
	out, err := exec.Command("php", append([]string{filepath.Join("testdata", "php", "harness.php")}, args...)...).Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			t.Fatalf("php %v: %v\n%s", args, err, exit.Stderr)
		}
		t.Fatalf("php %v: %v", args, err)
	}
	return out
}

func TestPHPRoundTrip(t *testing.T) {
	if os.Getenv("PERMISSION_PHP_AUTOLOAD") == "" {
		t.Skip("set PERMISSION_PHP_AUTOLOAD to the vendor/autoload.php of testdata/php to run PHP")
	}
	update := os.Getenv("PERMISSION_PHP_UPDATE") != ""
	for _, variant := range phpVariants {
		t.Run(variant.name, func(t *testing.T) {
			teams := "off"
			if variant.teams {
				teams = "teams"
			}
			database := filepath.Join(t.TempDir(), "database.sqlite")
			check(t, os.WriteFile(database, nil, 0o600))
			runPHP(t, "seed", database, teams)
			dump := runPHP(t, "dump", database, teams)
			before := runPHP(t, "inspect", database, teams)
			ctx := phpTablesApp(t, "sqlite:"+database, variant.teams, false, p.ForgetCachedPermissions(p.ForgetPHPCache))
			assertSameView(t, goView(t, ctx, variant.teams), readPHPView(t, before))
			phpWrites(t, ctx, variant.teams)
			after := runPHP(t, "inspect", database, teams)
			assertSameView(t, goView(t, ctx, variant.teams), readPHPView(t, after))
			if update {
				fixture := filepath.Join("testdata", "php", variant.name)
				check(t, os.WriteFile(fixture+".sql", dump, 0o644))
				check(t, os.WriteFile(fixture+".json", before, 0o644))
				check(t, os.WriteFile(fixture+"-after-go.json", after, 0o644))
			}
		})
	}
}
