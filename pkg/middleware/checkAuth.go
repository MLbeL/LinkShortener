package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/MLbeL/LinkShortener/configs"
	"github.com/MLbeL/LinkShortener/pkg/jwt"
)

type key string

const (
	CtxEmailKey key = "CtxEmailKey"
)

func CheckAuthorization(next http.Handler, config *configs.Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(http.StatusText(http.StatusUnauthorized)))
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		isValid, data := jwt.NewJWT(config.Auth.Secret).Parse(token)
		if !isValid {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(http.StatusText(http.StatusUnauthorized)))
			return
		}
		r.Context()
		ctx := context.WithValue(r.Context(), CtxEmailKey, data.Email)
		req := r.WithContext(ctx)
		next.ServeHTTP(w, req)
	})
}
