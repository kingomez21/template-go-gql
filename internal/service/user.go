package service

import (
	"context"
	"fmt"
	"template-go-gql/graph/model"
	"template-go-gql/internal/store"
)


func (cs *ControllerService) GetUsers(ctx context.Context) ([]*model.User, error) {
	// 1. Recuperamos el valor usando nuestro helper
	token := store.GetToken(ctx)

	// 2. Usamos el valor (ejemplo: validación)
	if token == "" {
		return nil, fmt.Errorf("acceso denegado: falta el header Authorization")
	}

	var userList []*model.User

	user := &model.User{
		ID:       "1",
		Name:     "Juan " + token,
		Email:    "juan@gmail.com",
		IsActive: true,
	}

	userList = append(userList, user)

	return userList, nil
}

func (cs *ControllerService) PostUser(ctx context.Context, user *model.UserInput) (*string, error) {
	// 1. Recuperamos el valor usando nuestro helper
	token := store.GetToken(ctx)
	// 2. Usamos el valor (ejemplo: validación)
	if token == "" {
		return nil, fmt.Errorf("acceso denegado: falta el header Authorization")
	}

	message := "guardado " + user.Name

	return &message, nil
}
