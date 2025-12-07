package middleware

import (
	"context"
	"net/http"
	"template-go-gql/internal/store"
)

// Middleware captura el header y lo inyecta en el contexto
func RootMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Buscamos el header (ejemplo: Authorization)
		token := r.Header.Get("Authorization")

		// 2. Si quieres, aquí podrías validar el token o decodificar un JWT.
		// Por simplicidad, solo pasaremos el string crudo al contexto.
		
		// 3. Creamos un nuevo contexto con el valor
		ctx := context.WithValue(r.Context(), store.UserTokenKey, token)

		// 4. Pasamos el control al siguiente handler con el NUEVO contexto
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}