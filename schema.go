package permission

import (
	"context"

	"go.laravel.com/schema"
)

func createTables(ctx context.Context, c Config) error {
	if c.phpTables {
		return createPHPTables(ctx, c)
	}
	t, n := c.Tables, c.Columns
	if err := schema.Create(ctx, t.Permissions, func(b *schema.Blueprint) {
		b.BigIncrements(n.Key)
		b.String(n.Name).Length(191)
		b.String(n.Guard).Length(64)
		b.Unique(n.Name, n.Guard)
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, t.Roles, func(b *schema.Blueprint) {
		b.BigIncrements(n.Key)
		b.String(n.Name).Length(191)
		b.String(n.Guard).Length(64)
		b.String(n.Team).Length(64).Default("")
		b.Unique(n.Name, n.Guard, n.Team)
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, t.RolePermissions, func(b *schema.Blueprint) {
		b.ForeignID(n.RoleID).References(t.Roles, n.Key).CascadeOnDelete()
		b.ForeignID(n.PermissionID).References(t.Permissions, n.Key).CascadeOnDelete()
		b.Primary(n.RoleID, n.PermissionID)
	}); err != nil {
		return err
	}
	for _, pivot := range []struct{ table, key, target string }{{t.ModelRoles, n.RoleID, t.Roles}, {t.ModelPermissions, n.PermissionID, t.Permissions}} {
		if err := schema.Create(ctx, pivot.table, func(b *schema.Blueprint) {
			b.ForeignID(pivot.key).References(pivot.target, n.Key).CascadeOnDelete()
			b.String("model_type").Length(100)
			b.String(n.ModelID).Length(191)
			b.String(n.Guard).Length(64)
			b.String(n.Team).Length(64).Default("")
			b.Primary(pivot.key, "model_type", n.ModelID, n.Guard, n.Team)
			b.Index("model_type", n.ModelID, n.Guard, n.Team)
		}); err != nil {
			return err
		}
	}
	return nil
}

// createPHPTables creates the tables of spatie/laravel-permission's PHP
// migration, with team columns only when teams are on.
func createPHPTables(ctx context.Context, c Config) error {
	t, n := c.Tables, c.Columns
	if err := schema.Create(ctx, t.Permissions, func(b *schema.Blueprint) {
		b.BigIncrements(n.Key)
		b.String(n.Name)
		b.String(n.Guard)
		b.Timestamps()
		b.Unique(n.Name, n.Guard)
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, t.Roles, func(b *schema.Blueprint) {
		b.BigIncrements(n.Key)
		if c.Teams {
			b.ForeignID(n.Team).Nullable().Index()
		}
		b.String(n.Name)
		b.String(n.Guard)
		b.Timestamps()
		if c.Teams {
			b.Unique(n.Team, n.Name, n.Guard)
		} else {
			b.Unique(n.Name, n.Guard)
		}
	}); err != nil {
		return err
	}
	for _, pivot := range []struct{ table, key, target string }{{t.ModelPermissions, n.PermissionID, t.Permissions}, {t.ModelRoles, n.RoleID, t.Roles}} {
		if err := schema.Create(ctx, pivot.table, func(b *schema.Blueprint) {
			b.ForeignID(pivot.key).References(pivot.target, n.Key).CascadeOnDelete()
			b.String("model_type")
			b.ForeignID(n.ModelID)
			b.Index(n.ModelID, "model_type")
			if c.Teams {
				b.ForeignID(n.Team).Index()
				b.Primary(n.Team, pivot.key, n.ModelID, "model_type")
			} else {
				b.Primary(pivot.key, n.ModelID, "model_type")
			}
		}); err != nil {
			return err
		}
	}
	return schema.Create(ctx, t.RolePermissions, func(b *schema.Blueprint) {
		b.ForeignID(n.PermissionID).References(t.Permissions, n.Key).CascadeOnDelete()
		b.ForeignID(n.RoleID).References(t.Roles, n.Key).CascadeOnDelete()
		b.Primary(n.PermissionID, n.RoleID)
	})
}
