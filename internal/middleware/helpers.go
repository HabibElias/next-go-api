package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/go-chi/chi"
)

func StripSlashes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL == nil || r.URL.Path == "/" {
			next.ServeHTTP(w, r)
			return
		}

		if strings.HasSuffix(r.URL.Path, "/") {
			newPath := strings.TrimRight(r.URL.Path, "/")
			if newPath == "" {
				newPath = "/"
			}
			// Create a fresh chi RouteContext so the router will re-match the new path
			ctx := context.WithValue(r.Context(), chi.RouteCtxKey, chi.NewRouteContext())
			r2 := r.Clone(ctx)
			r2.URL.Path = newPath
			next.ServeHTTP(w, r2)
			return
		}

		next.ServeHTTP(w, r)
	})
}
