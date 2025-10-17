package grpc

import (
	"fmt"
	"net"

	fhir_v1 "github.com/example/goserver/api/proto/v1"
	"github.com/example/goserver/internal/server/grpc/handler"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// Config holds the gRPC server configuration
type Config struct {
	Port int
}

// Server represents a gRPC server
type Server struct {
	config     Config
	grpcServer *grpc.Server
	logger     *zap.Logger
}

// NewServer creates a new gRPC server
func NewServer(config Config, fhirHandler *handler.FHIRHandler, logger *zap.Logger) (*Server, error) {
	if logger == nil {
		var err error
		logger, err = zap.NewProduction()
		if err != nil {
			return nil, fmt.Errorf("failed to create logger: %w", err)
		}
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Register services
	fhir_v1.RegisterFHIRServiceServer(grpcServer, fhirHandler)

	// Register reflection service for grpcurl
	reflection.Register(grpcServer)

	return &Server{
		config:     config,
		grpcServer: grpcServer,
		logger:     logger,
	}, nil
}

// Start starts the gRPC server
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.config.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	s.logger.Info("gRPC server started", zap.String("address", addr))
	if err := s.grpcServer.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}

	return nil
}

// Stop stops the gRPC server
func (s *Server) Stop() {
	s.logger.Info("Stopping gRPC server")
	s.grpcServer.GracefulStop()
}
