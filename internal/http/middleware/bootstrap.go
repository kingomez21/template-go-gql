package middleware

import (
	"net/http"
)

type Middleware func(http.Handler) http.Handler

// Middleware central de la APP
func RootMiddleware(h http.Handler) http.Handler {
	// Define el orden: El primero de la lista es el primero en ejecutarse
	middlewares := []Middleware{
		CorsMiddleware,   // 1. Primero gestiona CORS
		AuthMiddleware,   // 2. Luego extrae usuario
		TenantMiddleware, // 3. Obtener el tenant
	}

	// Loop para envolverlos automáticamente
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}

	return h
}
