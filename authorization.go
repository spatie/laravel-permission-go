package permission

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// ResolveSubject must authenticate through the application's session or token
// guard. A nil subject denotes a guest. Never trust a request's raw user ID.
type ResolveSubject func(*web.Request) (*Subject, error)
type Authorization[R RoleModel, P Grant] struct{ Resolve ResolveSubject }

func Authorize(resolve ResolveSubject) Authorization[Role, Permission] {
	return Authorization[Role, Permission]{Resolve: resolve}
}

// Before can implement super-admin or suspension rules for policy and middleware
// checks. Direct HasPermissionTo checks deliberately do not call this hook.
func (u *User[R, P]) Can(ctx context.Context, ref Ref) (bool, error) {
	if before := u.registrar.config.Before; before != nil {
		handled, allowed, err := before(ctx, u.subject, ref)
		if err != nil || handled {
			return allowed, err
		}
	}
	return u.CheckPermissionTo(ctx, ref)
}

func (a Authorization[R, P]) Permissions(refs ...Ref) web.Middleware {
	return a.middleware(false, true, refs)
}
func (a Authorization[R, P]) Roles(refs ...Ref) web.Middleware {
	return a.middleware(true, false, refs)
}
func (a Authorization[R, P]) RolesOrPermissions(refs ...Ref) web.Middleware {
	return a.middleware(true, true, refs)
}
func (a Authorization[R, P]) middleware(roles, permissions bool, refs []Ref) web.Middleware {
	return web.MiddlewareFunc(func(req *web.Request, next web.Next) *web.Response {
		subject, err := a.Resolve(req)
		if err != nil {
			return web.Fail(err)
		}
		if subject == nil {
			return web.Abort(401)
		}
		u, err := FromModels[R, P](req).User(*subject)
		if err != nil {
			return web.Fail(err)
		}
		if permissions {
			for _, ref := range refs {
				ok, err := u.Can(req, ref)
				if err != nil {
					return web.Fail(err)
				}
				if ok {
					return next(req)
				}
			}
		}
		if roles {
			ok, err := u.HasAnyRole(req, refs...)
			if err != nil {
				return web.Fail(err)
			}
			if ok {
				return next(req)
			}
		}
		return web.Abort(403)
	})
}

// Ability composes package grants with go.laravel.com v0.1 typed policies,
// where auth.Ability receives only the user. Its result converts to that
// auth.Ability. Use ContextAbility with go.laravel.com v0.2 and later.
func (r *Registrar[R, P]) Ability[T any](ctx context.Context, subject func(*T) Subject, ref Ref) func(*T) error {
	return func(model *T) error {
		return r.authorize(ctx, subject(model), ref)
	}
}

// ContextAbility composes package grants with go.laravel.com v0.2 typed
// policies, where auth.Ability receives the request context with the user.
// Its result converts to that auth.Ability.
func (r *Registrar[R, P]) ContextAbility[T any](subject func(*T) Subject, ref Ref) func(context.Context, *T) error {
	return func(ctx context.Context, model *T) error {
		return r.authorize(ctx, subject(model), ref)
	}
}

func (r *Registrar[R, P]) authorize(ctx context.Context, subject Subject, ref Ref) error {
	u, err := r.User(subject)
	if err != nil {
		return err
	}
	ok, err := u.Can(ctx, ref)
	if err != nil {
		return err
	}
	return auth.Allow(ok)
}
