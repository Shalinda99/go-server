// internal/domain/service/patient_service.go
package service

import (
	"context"

	"github.com/example/goserver/internal/domain/entity"
)

// PatientService defines the interface for patient-related operations
type PatientService interface {
	// GetPatient retrieves a patient by ID
	GetPatient(ctx context.Context, id string) (*entity.Patient, error)

	// SavePatient saves a patient to the database
	SavePatient(ctx context.Context, patient *entity.Patient) (string, error)

	// StartConversation initiates a conversation session
	StartConversation(ctx context.Context, sessionID string, patientID string) (string, error)
}
