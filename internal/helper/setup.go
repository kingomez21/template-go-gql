package helper

// Estructura que controla los metodos helpers
type ControllerHelper struct {
	dbCon string
}

// Inyeccion de dependencias para los metodos
func NewControllerHelper(dbCon string) *ControllerHelper {
	return &ControllerHelper{
		dbCon: dbCon,
	}
}