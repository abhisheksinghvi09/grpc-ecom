package main

import (
	"context"
	"log"
	"net"
	"os"

	"github.com/abhisheksinghvi09/grpc-ecom/orderd/internal/db"
	"github.com/abhisheksinghvi09/grpc-ecom/orderd/internal/service"
	order "github.com/abhisheksinghvi09/grpc-ecom/pb/proto/order/v1"
	user "github.com/abhisheksinghvi09/grpc-ecom/pb/proto/user/v1"
	grpcprom "github.com/grpc-ecosystem/go-grpc-prometheus"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	serviceName = "oderd"
	metricsPort = ":9092"
)

// Register Metrics
var (
	grpcMetrics = grpcprom.NewServerMetrics()
)

func main() {
	// Read .env file as environment varibles
	err := godotenv.Load("../.env")
	if err != nil {
		log.Println(".env file not found, using environment vairables")
	}

	// DB URL
	dbURL := os.Getenv("ORDER_DB_URL")
	if dbURL == "" {
		log.Fatal("ORDER_DB_URL is required")
	}

	// Jaegar URL
	jaegerURL := os.Getenv("USER_JAEGER_URL")
	if jaegerURL == "" {
		log.Fatal("USER_JAEGER_URL is required")
	}

	// Initialize database
	dbProvider := db.New(dbURL)

	ctx := context.Background()
	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithInsecure(), otlptracegrpc.WithEndpoint(jaegerURL))
	if err != nil {
		log.Fatalf("failed to create OTLP trace exporter: %v", err)
	}

	tracerProvider := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(serviceName),
		)),
	)

	defer func() {
		tracerProvider.Shutdown(context.Background())
	}()

	otel.SetTracerProvider(tracerProvider)

	serverHandler := otelgrpc.NewServerHandler(
		otelgrpc.WithTracerProvider(tracerProvider),
	)
	server := grpc.NewServer(
		grpc.StatsHandler(serverHandler),
		grpc.ChainUnaryInterceptor(
			grpcMetrics.UnaryServerInterceptor(),
		),
		grpc.ChainStreamInterceptor(
			grpcMetrics.StreamServerInterceptor(),
		),
	)

	defer func() {
		tracerProvider.Shutdown(context.Background())
	}()

	otel.SetTracerProvider(tracerProvider)

	// Get User Service URL
	userServiceURL := os.Getenv("USER_SERVICE_URL")
	if userServiceURL == "" {
		log.Fatal("USER_SERVICE_URL is required")
	}

	// Create UserServiceClient using gRPC
	grpcConn, err := grpc.NewClient(userServiceURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to dial UserService: %v", err)
	}

	if err != nil {
		log.Fatalf("Failed to dial UserService: %v", err)
	}

	defer grpcConn.Close()

	userServiceClient := user.NewUserServiceClient(grpcConn)

	// Create a new gRPC server
	server = grpc.NewServer()

	// Register OrderService with gRPC
	orderService := service.New(
		service.Config{},
		service.Dependencies{
			DBProvider:    dbProvider,
			UserService:   userServiceClient,
			TraceProvider: tracerProvider,
		},
	)
	order.RegisterOrderServiceServer(server, orderService)

	// Start gRPC server
	listener, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	log.Println("gRPC Server is running on port 50052...")
	if err := server.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
