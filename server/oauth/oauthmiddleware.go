package oauth

import (
	"context"
	"net/http"
	"strings"

	"github.com/cpamp/go-mcp/server"
)

func OAuthMiddleware(m server.MCPServerInterface, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == m.GetMetadataURI() || r.URL.Path == m.GetHealthURI() {
			next.ServeHTTP(w, r)
			return
		}
		if m.GetOAuthEnabled() == false {
			next.ServeHTTP(w, r)
			return
		}

		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", wwwAuthenticateHeader(m, r, "no_authorization"))
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			w.Header().Set("WWW-Authenticate", wwwAuthenticateHeader(m, r, "invalid_authorization_format"))
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		token := strings.TrimSpace(parts[1])
		if token == "" {
			w.Header().Set("WWW-Authenticate", wwwAuthenticateHeader(m, r, "empty_token"))
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := r.Context()
		ir, err := validateToken(m, ctx, token)
		if err != nil {
			w.Header().Set("WWW-Authenticate", wwwAuthenticateHeader(m, r, "invalid_token"))
			http.Error(w, "unauthorized: "+err.Error(), http.StatusUnauthorized)
			return
		}
		ctx = context.WithValue(ctx, "introspection", ir)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
