package service

import (
	"context"
	"errors"
	"strings"

	user "github.com/abhisheksinghvi09/grpc-ecom/pb/proto/user/v1"
	"github.com/abhisheksinghvi09/grpc-ecom/userd/db"
	"gorm.io/gorm"
)

// Register API to register a new user
// Permission: none
func (s *service) Register(ctx context.Context, req *user.RegisterRequest) (*user.RegisterResponse, error) {
	ctx, span := s.trace.Start(ctx, "Register")
	defer span.End()

	name := req.GetName()
	email := req.GetEmail()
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
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			registerMetrics.WithLabelValues(userExistsResultLabel).Inc()
			return nil, errors.New("user already exists")
		}
		return nil, err
	}
	registerMetrics.WithLabelValues(successResultLabel).Inc()
	return &user.RegisterResponse{
		UserId: resUser.ID,
	}, nil
}
