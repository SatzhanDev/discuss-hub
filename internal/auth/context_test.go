package auth

import (
	"context"
	"testing"

	"discuss-hub/internal/db"
)

func TestUserFromContext(t *testing.T) {
	t.Run("guest", func(t *testing.T) {
		if _, ok := UserFromContext(context.Background()); ok {
			t.Error("empty context: want guest, got user")
		}
	})

	t.Run("nil user is a guest", func(t *testing.T) {
		ctx := WithUser(context.Background(), nil)
		if _, ok := UserFromContext(ctx); ok {
			t.Error("nil user: want guest, got user")
		}
	})

	t.Run("logged in", func(t *testing.T) {
		want := &db.User{ID: "u1", Username: "alice"}
		got, ok := UserFromContext(WithUser(context.Background(), want))
		if !ok || got != want {
			t.Errorf("got %v, %v; want %v, true", got, ok, want)
		}
	})
}
