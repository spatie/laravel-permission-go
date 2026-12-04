package permission

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/db"
)

// PHPCacheKey is the key under which spatie/laravel-permission caches the
// permission registry in PHP, its default permission.cache.key setting.
const PHPCacheKey = "spatie.permission.cache"

// ForgetCachedPermissions calls forget after every committed change to roles,
// permissions and their assignments, where PHP calls forgetCachedPermissions.
// This package reads grants live. A PHP application sharing the tables caches
// them, and would otherwise keep serving its copy until it expires.
func ForgetCachedPermissions(forget func(context.Context) error) func(*Config) {
	return func(c *Config) { c.forgetCache = forget }
}

// ForgetPHPCache forgets PHPCacheKey in the default cache store. It reaches the
// PHP application's cache when both use the same store and CACHE_PREFIX:
//
//	permission.New(permission.ForgetCachedPermissions(permission.ForgetPHPCache))
func ForgetPHPCache(ctx context.Context) error { return cache.Forget(ctx, PHPCacheKey) }

func (r *Registrar[R, P]) forgetCachedPermissions(ctx context.Context) error {
	if r.config.forgetCache == nil {
		return nil
	}
	return db.AfterCommit(ctx, r.config.forgetCache)
}
