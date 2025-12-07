package store

import "context"


func GetToken(ctx context.Context) string {
	val := ctx.Value(UserTokenKey)
	if val == nil {
		return ""
	}
	return val.(string)
}

func GetTenant(ctx context.Context) string {
	val := ctx.Value(TenantKey)
	if val == nil {
		return "pmsapp"
	}
	return val.(string)
}