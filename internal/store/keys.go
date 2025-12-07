package store

// tipo de dato para el context
type contextKey string

// keys de los contextos
const UserTokenKey contextKey = "userToken"
const TenantKey contextKey = "tenant"
