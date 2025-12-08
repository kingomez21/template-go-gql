package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"
	"template-go-gql/internal/store" // Asumo que aquí guardas tus keys de contexto
)

// Configuración opcional: dominios que NO deben ser considerados tenants
var reservedSubdomains = map[string]bool{
	"www":     true,
	"api":     true,
	"admin":   true,
	"graphql": true,
}

func TenantMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Obtener el Host (ej: "cliente1.tu-sitio.com:8080")
		host := r.Host

		// 2. Limpiar el puerto (si existe)
		// net.SplitHostPort separa "host:port". Si falla, asumimos que no hay puerto.
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}

		// 3. Lógica de extracción del Subdominio
		// Dividimos por puntos. Ej: ["cliente1", "tu-sitio", "com"]
		parts := strings.Split(host, ".")

		var tenantID string

		// Validamos según el entorno (Local vs Prod)
		// Caso A: Localhost (ej: localhost) -> No hay tenant
		if host == "localhost" {
			// Puedes dejarlo vacío o asignar un tenant 'default' para desarrollo
			tenantID = "pmsapp"
		} else if len(parts) >= 2 {
			// Caso B: Subdominio real (ej: cliente1.localhost o cliente1.miweb.com)
			subdomain := parts[0]

			// Verificamos que no sea "www" o "api"
			if !reservedSubdomains[subdomain] {
				tenantID = subdomain
			}
		}

		// 4. Si no encontramos tenant, decidimos qué hacer.
		// Opción A: Dejar pasar pero sin tenant (la app debe manejarlo).
		// Opción B: Retornar error 400/404 aquí mismo si el tenant es obligatorio.
		if tenantID == "" {
			// Por ahora permitimos pasar, pero podrías descomentar esto:
			http.Error(w, "Subdominio de inquilino no encontrado", http.StatusBadRequest)
			return
		}

		// 5. Guardar en el contexto
		ctx := context.WithValue(r.Context(), store.TenantKey, tenantID)

		// 6. Siguiente
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}