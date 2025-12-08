package handler

import (
	"context"
	"template-go-gql/graph/model"
	"template-go-gql/internal/service"
)

type UserHandler struct{}

func (u *UserHandler) List(ctx context.Context) ([]*model.User, error) {
	users := service.NewControllerService("conexion DB con tenant")
	return users.GetUsers(ctx)
}

func (u *UserHandler) Create(ctx context.Context, user *model.UserInput) (*string, error) {
	created := service.NewControllerService("conexion db con tenant")
	return created.PostUser(ctx, user)
}
