package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/example/goserver/config"
	"github.com/example/goserver/internal/app"
	"github.com/example/goserver/internal/infrastructure/logger"
	"github.com/example/goserver/internal/repository/neo4j"
	grpcserver "github.com/example/goserver/internal/server/grpc"
	"github.com/example/goserver/internal/server/grpc/handler"
	"go.uber.org/zap"
)

func printStartupBanner() {
	fmt.Println(`
  ______ _    _   _____   _____  
 |  ____| |  | | |_   _| |  __ \ 
 | |__  | |__| |   | |   | |__) |
 |  __| |  __  |   | |   |  _  / 
 | |    | |  | |  _| |_  | | \ \ 
 | |    |_|  |_| |_____| | |  \ \
                              
 🔗  FHIR Neo4j go-server is now running...
`)
}

// Mock MCPClient implementation
type mockMCPClient struct{}

func (m *mockMCPClient) InitiateSession(sessionID, patientID string) error {
	fmt.Printf("MCP session started: sessionID=%s, patientID=%s\n", sessionID, patientID)
	return nil
}

// Mock GeminiClient implementation
type mockGeminiClient struct{}

func (g *mockGeminiClient) SendToGemini(ctx context.Context, sessionID string, metaStats map[string]interface{}) (string, error) {
	return fmt.Sprintf("Gemini AI response for session %s with meta: %v", sessionID, metaStats), nil
}

func main() {
	// Create context that listens for the interrupt signal from the OS
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log, err := logger.New(cfg.Log.Level, cfg.Log.Format)
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	printStartupBanner()
	log.Info("Starting FHIR Neo4j Loader")

	// Initialize Neo4j connection
	neo4jConn, err := neo4j.NewConnection(neo4j.Config{
		URI:      cfg.Neo4j.URI,
		Username: cfg.Neo4j.Username,
		Password: cfg.Neo4j.Password,
		Database: cfg.Neo4j.Database,
	}, log)
	if err != nil {
		log.Fatal("Failed to connect to Neo4j", zap.Error(err))
	}
	defer neo4jConn.Close(ctx)

	// Initialize repositories
	patientRepo := neo4j.NewPatientRepository(neo4jConn, log)
	neo4jMetaRepo := neo4j.NewNeo4jRepository(neo4jConn, log)

	// Initialize external clients
	mcpClient := &mockMCPClient{}
	geminiClient := &mockGeminiClient{}

	// Initialize application services
	patientApp := app.NewPatientApp(patientRepo, log, mcpClient, neo4jMetaRepo, geminiClient)

	// Initialize gRPC handlers
	fhirHandler := handler.NewFHIRHandler(patientApp, log)

	// Initialize gRPC server
	grpcServer, err := grpcserver.NewServer(grpcserver.Config{
		Port: cfg.Server.GRPC.Port,
	}, fhirHandler, log)
	if err != nil {
		log.Fatal("Failed to create gRPC server", zap.Error(err))
	}

	// Start gRPC server in a goroutine
	go func() {
		log.Info("Starting gRPC server", zap.Int("port", cfg.Server.GRPC.Port))
		if err := grpcServer.Start(); err != nil {
			log.Fatal("Failed to start gRPC server", zap.Error(err))
		}
	}()

	// Initialize REST server if enabled
	//if cfg.Server.REST.Enabled {
	//	log.Info("REST server is enabled but not implemented yet")
	//	// TODO: Implement REST server
	//}

	// Wait for interrupt signal
	<-ctx.Done()

	// Shutdown gracefully
	log.Info("Shutting down...")
	grpcServer.Stop()
	log.Info("Shutdown complete")
}
