package service

// Struct que controla e inicializa todos los servicios
type ControllerService struct {
	dbCon string
}

// Inyeccion de dependecias, por ejemplo la conexion a la DB
func NewControllerService(dbCon string) *ControllerService {
	return &ControllerService{
		dbCon: dbCon,
	}
}