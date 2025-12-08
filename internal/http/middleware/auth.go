package middleware

import (
	"context"
	"net/http"
	"template-go-gql/internal/store"
)


func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		
		// Aquí tu lógica específica de Auth
		// Por ejemplo, si no hay token, podrías rechazar la petición aquí mismo
		/* if token == "" { 
			http.Error(w, "Forbidden", http.StatusForbidden)
			return 
		} */

		ctx := context.WithValue(r.Context(), store.UserTokenKey, token)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}