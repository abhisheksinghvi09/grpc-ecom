package main

import (
	"log"
	"net"
	"os"

	userpb "github.com/abhisheksinghvi09/grpc-ecom/pb/proto/user/v1"
	"github.com/abhisheksinghvi09/grpc-ecom/userd/db"
	"github.com/abhisheksinghvi09/grpc-ecom/userd/service"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	// Read .env file as environment variables
	err := godotenv.Load("../.env")
	if err != nil {
		log.Println(".env file not found, using environment variables")
	}

	// DB URL
	dbURL := os.Getenv("USER_DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL is required")
	}

	// JWT Secret
	jwtSecret := os.Getenv("USER_JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	// Initialized Database
	dbProvider := db.New(dbURL)

	// Create a new gRPC server
	server := grpc.NewServer()

	//Register UserService with gRPC
	UserService := service.New(
		service.Config{
			JWTSecret: jwtSecret,
		},
		service.Dependencies{
			DBProvider: dbProvider,
		})
	userpb.RegisterUserServiceServer(server, UserService)

	// Start gRPC server
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	log.Println("gRPC Server is running on port 50051...")
	if err := server.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
