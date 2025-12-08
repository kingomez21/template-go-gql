# Iniciar un proyecto nuevo

- go mod init {nombre del proyecto}
- go get -tool github.com/99designs/gqlgen
- go tool gqlgen init (creacion de la estructura)


# Comando para cambio en los archivos .grapqhls
para generar otra vez los resolvers si haces un cambio, puedes usar cualquiera de los dos.

- go run github.com/99designs/gqlgen generate
- go generate ./...
