// Package auth handles passwords, sessions and the current user of a request.
package auth

import (
	"context"

	"discuss-hub/internal/db"
)

// userKey is a private type, so no other package can read or overwrite our context value.
type userKey struct{}

// WithUser returns a copy of ctx that carries the logged-in user.
func WithUser(ctx context.Context, u *db.User) context.Context {
	return context.WithValue(ctx, userKey{}, u)
}

// UserFromContext returns the logged-in user, or false for a guest.
func UserFromContext(ctx context.Context) (*db.User, bool) {
	u, ok := ctx.Value(userKey{}).(*db.User)
	return u, ok && u != nil
}
