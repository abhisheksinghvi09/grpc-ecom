package service

import (
	"context"
	"errors"
	"strings"

	user "github.com/abhisheksinghvi09/grpc-ecom/pb/proto/user/v1"
	"github.com/abhisheksinghvi09/grpc-ecom/userd/db"
)

func (s *service) Register(ctx context.Context, req *user.RegisterRequest) (*user.RegisterResponse, error) {
	name := req.GetName()
	email := req.Email
	password := req.GetPassword()

	if strings.TrimSpace(name) == "" {
		return nil, errors.New("name is required")
	}

	if strings.TrimSpace(email) == "" {
		return nil, errors.New("email is required")
	}

	if strings.TrimSpace(password) == "" {
		return nil, errors.New("password is required")
	}

	resUser, err := s.DBProvider.CreateUser(&db.User{
		Name:     name,
		Email:    email,
		Password: password,
	})

	if err != nil {
		return nil, err
	}

	ctx, span := s.trace.Start(ctx, "Register")
	defer span.End()

	return &user.RegisterResponse{
		UserId: resUser.ID,
	}, nil
}
