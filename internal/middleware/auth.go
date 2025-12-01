package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/HabibELias/next-go-api/internal/helpers"
	"github.com/HabibELias/next-go-api/pkg"
)

type ContextKey string

const (
	ContextKeySub   ContextKey = "sub"
	ContextKeyEmail ContextKey = "email"
)

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			helpers.RespondWithError(w, http.StatusUnauthorized, "missing authorization header")
			return
		}
		parts := strings.SplitN(auth, " ", 2)

		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			helpers.RespondWithError(w, http.StatusUnauthorized, "invalid authorization header")
			return
		}

		tokenStr := parts[1]

		claims, err := pkg.VerifyToken(tokenStr)

		if err != nil {
			helpers.RespondWithError(w, http.StatusUnauthorized, "invalid token claims")
			return
		}

		sub := claims.Sub
		email := claims.Email

		ctx := context.WithValue(r.Context(), ContextKeySub, sub)
		ctx = context.WithValue(ctx, ContextKeyEmail, email)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
