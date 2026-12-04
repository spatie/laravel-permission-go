package permission

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// ScopeRole filters a native model query by any of the named roles. modelType is
// the stored morph alias, modelKey the qualified native key column. Negative
// scopes use NOT IN, preserving models without any assignment.
func (r *Registrar[R, P]) ScopeRole[T any](ctx context.Context, q *model.Builder[T], modelType, modelKey, guard string, without bool, refs ...Ref) (*model.Builder[T], error) {
	guard = r.guard(guard)
	c := r.config.Columns
	ids := []any{}
	for _, ref := range refs {
		role, err := r.FindRole(ctx, ref, guard)
		if err != nil {
			return nil, err
		}
		ids = append(ids, role.GrantID())
	}
	models, err := r.pivot(ctx, r.config.Tables.ModelRoles, modelType, guard).WhereIn(c.RoleID, ids).Pluck[string](ctx, c.ModelID)
	if err != nil {
		return nil, err
	}
	if without {
		return q.WhereNotIn(modelKey, models), nil
	}
	return q.WhereIn(modelKey, models), nil
}

// ScopePermission checks stored exact grants, directly or through visible roles.
// Like PHP's query scopes, it does not expand wildcard patterns or super-admins.
func (r *Registrar[R, P]) ScopePermission[T any](ctx context.Context, q *model.Builder[T], modelType, modelKey, guard string, without bool, refs ...Ref) (*model.Builder[T], error) {
	guard = r.guard(guard)
	c := r.config.Columns
	ids := []any{}
	for _, ref := range refs {
		p, err := r.FindPermission(ctx, ref, guard)
		if err != nil {
			return nil, err
		}
		ids = append(ids, p.GrantID())
	}
	direct := r.pivot(ctx, r.config.Tables.ModelPermissions, modelType, guard).WhereIn(c.PermissionID, ids).Select(c.ModelID)
	roleIDs := db.Table(r.config.Tables.RolePermissions).WhereIn(c.PermissionID, ids).Select(c.RoleID)
	visible := r.visibleRoles(ctx, r.models.Roles().Where(c.Guard, "=", guard)).WhereIn(c.Key, roleIDs).Select(c.Key)
	inherited := r.pivot(ctx, r.config.Tables.ModelRoles, modelType, guard).WhereIn(c.RoleID, visible).Select(c.ModelID)
	models, err := direct.Union(inherited).Pluck[string](ctx, c.ModelID)
	if err != nil {
		return nil, err
	}
	if without {
		return q.WhereNotIn(modelKey, models), nil
	}
	return q.WhereIn(modelKey, models), nil
}

// pivot selects a model pivot's rows for one model type, guard and the active
// team. PHP tables have no guard column on the pivot, so the guard is matched
// through the role or permission, as PHP does.
func (r *Registrar[R, P]) pivot(ctx context.Context, table, modelType, guard string) *db.Query {
	c := r.config.Columns
	q := db.Table(table).Where("model_type", "=", modelType)
	if r.config.phpTables {
		q = q.WhereIn(r.pivotKey(table), r.grantsInGuard(table, guard))
	} else {
		q = q.Where(c.Guard, "=", guard)
	}
	if r.pivotTeams() {
		q = q.Where(c.Team, "=", r.teamValue(ctx))
	}
	return q
}
func (r *Registrar[R, P]) pivotKey(table string) string {
	if table == r.config.Tables.ModelRoles {
		return r.config.Columns.RoleID
	}
	return r.config.Columns.PermissionID
}
func (r *Registrar[R, P]) grantsInGuard(table, guard string) *db.Query {
	c := r.config.Columns
	if table == r.config.Tables.ModelRoles {
		return r.models.Roles().Where(c.Guard, "=", guard).Select(c.Key)
	}
	return r.models.Permissions().Where(c.Guard, "=", guard).Select(c.Key)
}

// onPivot constrains a relationship query through a model pivot to the guard
// and active team, for the pivot columns the configured tables have.
func (r *Registrar[R, P]) onPivot[T any](ctx context.Context, q *model.Builder[T], table, guard string) *model.Builder[T] {
	c := r.config.Columns
	if !r.config.phpTables {
		q = q.Where(table+"."+c.Guard, "=", guard)
	}
	if r.pivotTeams() {
		q = q.Where(table+"."+c.Team, "=", r.teamValue(ctx))
	}
	return q
}
func (r *Registrar[R, P]) pivotTeams() bool { return !r.config.phpTables || r.config.Teams }

// teamValue is the active team as stored on pivots and roles. PHP stores no
// team as NULL, which Go's own tables store as an empty string.
func (r *Registrar[R, P]) teamValue(ctx context.Context) any {
	team := r.team(ctx)
	if r.config.phpTables && team == "" {
		return nil
	}
	return team
}

// visibleRoles keeps global roles and roles of the active team.
func (r *Registrar[R, P]) visibleRoles(ctx context.Context, q *model.Builder[R]) *model.Builder[R] {
	c := r.config.Columns
	if !r.config.phpTables {
		return q.WhereIn(c.Team, []string{"", r.team(ctx)})
	}
	if !r.config.Teams {
		return q
	}
	team := r.teamValue(ctx)
	visible := db.Table(r.config.Tables.Roles).WhereGroup(func(q *db.Query) *db.Query {
		return q.Where(c.Team, "=", nil).OrWhere(c.Team, "=", team)
	})
	return q.WhereIn(c.Key, visible.Select(c.Key))
}
func (r *Registrar[R, P]) rolesInTeam(q *model.Builder[R], team string) *model.Builder[R] {
	c := r.config.Columns
	switch {
	case !r.config.phpTables:
		return q.Where(c.Team, "=", team)
	case !r.config.Teams:
		return q
	}
	var value any
	if team != "" {
		value = team
	}
	return q.WhereIn(c.Key, db.Table(r.config.Tables.Roles).Where(c.Team, "=", value).Select(c.Key))
}

// TeamIDs returns the user's role-assignment teams without changing active scope.
func (u *User[R, P]) TeamIDs(ctx context.Context) ([]string, error) {
	r, c := u.registrar, u.registrar.config.Columns
	if !r.config.Teams {
		return []string{}, nil
	}
	roles := r.models.Roles().Where(c.Guard, "=", u.subject.Guard).Select(c.Key)
	q := db.Table(r.config.Tables.ModelRoles).Where("model_type", "=", u.subject.Type).Where(c.ModelID, "=", u.subject.ID)
	if !r.config.phpTables {
		q = q.Where(c.Guard, "=", u.subject.Guard).Where(c.Team, "!=", "")
	}
	return q.WhereIn(c.RoleID, roles).Distinct().OrderBy(c.Team).Pluck[string](ctx, c.Team)
}

func (r *Registrar[R, P]) ScopeTeam[T any](ctx context.Context, q *model.Builder[T], modelType, modelKey, guard string, without bool, teams ...string) (*model.Builder[T], error) {
	c := r.config.Columns
	roles := r.models.Roles().Where(c.Guard, "=", r.guard(guard)).Select(c.Key)
	models := db.Table(r.config.Tables.ModelRoles).Where("model_type", "=", modelType).WhereIn(c.Team, teams).WhereIn(c.RoleID, roles).Select(c.ModelID)
	if !r.config.phpTables {
		models = models.Where(c.Guard, "=", r.guard(guard))
	}
	if !r.config.Teams {
		models = models.WhereIn(c.RoleID, []any{})
	}
	ids, err := models.Pluck[string](ctx, c.ModelID)
	if err != nil {
		return nil, err
	}
	if without {
		return q.WhereNotIn(modelKey, ids), nil
	}
	return q.WhereIn(modelKey, ids), nil
}
