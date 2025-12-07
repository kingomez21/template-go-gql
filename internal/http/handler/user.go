package handler

import (
	"context"
	"template-go-gql/graph/model"
	"template-go-gql/internal/service"
)

type UserHandler struct {}

func (u *UserHandler) List(ctx context.Context) ([]*model.User, error) {
	return service.GetUsers(ctx)
}

func (u *UserHandler) Create(ctx context.Context, user *model.UserInput) (*string, error) {
	return service.PostUser(ctx, user)
}
