package core

import "context"

type requestRoleKey struct{}

func WithRequestRole(ctx context.Context, role Role) context.Context {
	return context.WithValue(ctx, requestRoleKey{}, role)
}

func RequestRole(ctx context.Context) (Role, bool) {
	role, ok := ctx.Value(requestRoleKey{}).(Role)
	return role, ok
}
