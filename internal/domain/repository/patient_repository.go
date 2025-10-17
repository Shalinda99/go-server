package repository

import (
	"context"

	"github.com/example/goserver/internal/domain/entity"
)

// PatientRepository defines the interface for patient data access
type PatientRepository interface {
	// GetByID retrieves a patient by ID
	GetByID(ctx context.Context, id string) (*entity.Patient, error)

	// SavePatient saves a patient to the database
	SavePatient(ctx context.Context, patient *entity.Patient) (string, error)
}
