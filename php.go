package permission

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// PHPRole is a role in the roles table that spatie/laravel-permission creates
// in PHP. That table has a team column only with teams on, so the model reads
// none and GrantTeam is empty.
type PHPRole struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	GuardName string     `json:"guard_name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

func (PHPRole) TableName() string    { return "roles" }
func (r PHPRole) GrantID() any       { return r.ID }
func (r PHPRole) GrantName() string  { return r.Name }
func (r PHPRole) GrantGuard() string { return r.GuardName }
func (PHPRole) GrantTeam() string    { return "" }

// PHPPermission is a permission in the permissions table that
// spatie/laravel-permission creates in PHP.
type PHPPermission struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	GuardName string     `json:"guard_name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

func (PHPPermission) TableName() string    { return "permissions" }
func (p PHPPermission) GrantID() any       { return p.ID }
func (p PHPPermission) GrantName() string  { return p.Name }
func (p PHPPermission) GrantGuard() string { return p.GuardName }

// PHPModels binds PHPRole and PHPPermission. Like PHP's models, they write
// created_at and updated_at, and a team role stores its team in team_id.
func PHPModels() Models[PHPRole, PHPPermission] {
	return Models[PHPRole, PHPPermission]{
		Roles: model.Query[PHPRole], Permissions: model.Query[PHPPermission],
		CreateRole: func(ctx context.Context, name, guard, team string) (PHPRole, error) {
			r := PHPRole{Name: name, GuardName: guard}
			err := db.Transaction(ctx, func(ctx context.Context) error {
				if err := model.Create(ctx, &r); err != nil || team == "" {
					return err
				}
				_, err := db.Table(r.TableName()).Where("id", "=", r.ID).Update(ctx, db.Values{"team_id": team})
				return err
			})
			return r, err
		},
		CreatePermission: func(ctx context.Context, name, guard string) (PHPPermission, error) {
			p := PHPPermission{Name: name, GuardName: guard}
			err := model.Create(ctx, &p)
			return p, err
		},
	}
}
