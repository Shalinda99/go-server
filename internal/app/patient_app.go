package app

import (
	"context"
	"fmt"

	"github.com/example/goserver/internal/domain/entity"
	"github.com/example/goserver/internal/domain/repository"
	"github.com/example/goserver/internal/domain/service"
	"go.uber.org/zap"
)

// MCPClient abstracts MCP session initiation
type MCPClient interface {
	InitiateSession(sessionID, patientID string) error
}

// GeminiClient abstracts Gemini AI calls
type GeminiClient interface {
	SendToGemini(ctx context.Context, sessionID string, metaStats map[string]interface{}) (string, error)
}

// PatientApp implements the service.PatientService interface
type Neo4jRepository interface {
	FetchMetaStats(ctx context.Context) (map[string]interface{}, error)
}

type PatientApp struct {
	repo         repository.PatientRepository
	logger       *zap.Logger
	mcpClient    MCPClient
	neo4jRepo    Neo4jRepository
	geminiClient GeminiClient
}

// NewPatientApp creates a new patient application service
func NewPatientApp(repo repository.PatientRepository, logger *zap.Logger, mcp MCPClient, neo4j Neo4jRepository, gemini GeminiClient) service.PatientService {
	if logger == nil {
		var err error
		logger, err = zap.NewProduction()
		if err != nil {
			panic(err)
		}
	}
	return &PatientApp{
		repo:         repo,
		logger:       logger,
		mcpClient:    mcp,
		neo4jRepo:    neo4j,
		geminiClient: gemini,
	}
}

// GetPatient retrieves a patient by ID
func (a *PatientApp) GetPatient(ctx context.Context, id string) (*entity.Patient, error) {
	a.logger.Debug("Getting patient by ID", zap.String("id", id))
	return a.repo.GetByID(ctx, id)
}

// SavePatient saves a patient to the database
func (a *PatientApp) SavePatient(ctx context.Context, patient *entity.Patient) (string, error) {
	a.logger.Debug("Saving patient", zap.String("id", patient.ID))

	// Validate patient
	if err := validatePatient(patient); err != nil {
		return "", err
	}

	return a.repo.SavePatient(ctx, patient)
}

// StartConversation initiates a conversation with the patient
func (a *PatientApp) StartConversation(ctx context.Context, sessionID string, patientID string) (string, error) {
	a.logger.Info("Starting conversation", zap.String("sessionID", sessionID), zap.String("patientID", patientID))

	// 1. Connect to MCP Server & fetch session
	if err := a.mcpClient.InitiateSession(sessionID, patientID); err != nil {
		return "", fmt.Errorf("mcp session error: %w", err)
	}

	// 2. Fetch data from Neo4j via APOC
	meta, err := a.neo4jRepo.FetchMetaStats(ctx)
	if err != nil {
		return "", fmt.Errorf("neo4j query error: %w", err)
	}

	// 3. Call Gemini AI with relevant data
	resp, err := a.geminiClient.SendToGemini(ctx, sessionID, meta)
	if err != nil {
		return "", fmt.Errorf("gemini AI error: %w", err)
	}

	return resp, nil
}

// validatePatient validates a patient entity
func validatePatient(patient *entity.Patient) error {
	// Basic validation
	if patient == nil {
		return ErrInvalidPatient("patient is nil")
	}

	// Additional validation could be added here
	if patient.Name == "" {
		return ErrInvalidPatient("name cannot be empty")
	}

	if patient.Age <= 0 {
		return ErrInvalidPatient("age must be positive")
	}

	return nil
}

// ErrInvalidPatient represents an invalid patient error
type ErrInvalidPatient string

func (e ErrInvalidPatient) Error() string {
	return "invalid patient: " + string(e)
}
