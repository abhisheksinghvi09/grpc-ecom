package service

import (
	user "github.com/abhisheksinghvi09/grpc-ecom/pb/proto/user/v1"
	"github.com/abhisheksinghvi09/grpc-ecom/userd/db"
	"go.opentelemetry.io/otel/sdk/trace"
	otrace "go.opentelemetry.io/otel/trace"
)

type Config struct {
	JWTSecret string
}

type Dependencies struct {
	DBProvider    db.Provider
	TraceProvider *trace.TracerProvider
}

// Service implements the User service
type Service interface {
	user.UserServiceServer
}

type service struct {
	Config
	Dependencies
	trace otrace.Tracer
}

// New creates a new user service
func New(cfg Config, deps Dependencies) Service {
	trace := deps.TraceProvider.Tracer("service")
	return &service{
		Config:       cfg,
		Dependencies: deps,
		trace:        trace,
	}
}
