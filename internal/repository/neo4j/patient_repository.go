package neo4j

import (
	"context"
	"fmt"
	"github.com/example/goserver/internal/infrastructure/metrics"
	"time"

	"github.com/example/goserver/internal/domain/entity"
	"github.com/example/goserver/internal/domain/repository"
	"github.com/example/goserver/internal/infrastructure/errors"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"go.uber.org/zap"
)

// PatientRepository implements the repository.PatientRepository interface using Neo4j
type PatientRepository struct {
	conn   *Connection
	logger *zap.Logger
}

// NewPatientRepository creates a new Neo4j patient repository
func NewPatientRepository(conn *Connection, logger *zap.Logger) repository.PatientRepository {
	if logger == nil {
		logger = conn.Logger
	}
	return &PatientRepository{
		conn:   conn,
		logger: logger,
	}
}

// GetByID retrieves a patient by ID
func (r *PatientRepository) GetByID(ctx context.Context, id string) (*entity.Patient, error) {
	// Use repository logger
	log := r.logger

	// Input validation
	if id == "" {
		return nil, errors.New(errors.InvalidArgument, "patient ID cannot be empty")
	}

	log.Debug("Getting patient by ID", zap.String("id", id))

	// Record start time for metrics
	startTime := time.Now()

	result, err := r.conn.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (interface{}, error) {
		query := `
			MATCH (p:Patient {id: $id})
			RETURN p.id, p.name, p.age
		`
		result, err := tx.Run(ctx, query, map[string]interface{}{
			"id": id,
		})
		if err != nil {
			return nil, errors.Wrap(err, errors.Internal, "failed to execute query")
		}

		if result.Next(ctx) {
			record := result.Record()

			patientID, _ := record.Get("p.id")
			patientName, _ := record.Get("p.name")
			patientAge, _ := record.Get("p.age")

			// Convert to appropriate types
			id, _ := patientID.(string)
			name, _ := patientName.(string)

			// Handle age which might be stored as different numeric types
			var age int
			switch v := patientAge.(type) {
			case int:
				age = v
			case int64:
				age = int(v)
			case float64:
				age = int(v)
			default:
				age = 0
			}

			return entity.NewPatient(id, name, age), nil
		}

		return nil, errors.Newf(errors.NotFound, "patient with ID %s not found", id)
	})

	// Record metrics
	duration := time.Since(startTime)
	metrics.RecordRepositoryOperation("patient", "GetByID", duration, err)

	if err != nil {
		log.Error("Failed to get patient by ID",
			zap.String("id", id),
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return nil, err
	}

	patient, ok := result.(*entity.Patient)
	if !ok {
		err = errors.New(errors.Internal, "failed to cast result to Patient")
		log.Error("Failed to cast result",
			zap.String("id", id),
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return nil, err
	}

	log.Debug("Successfully retrieved patient",
		zap.String("id", id),
		zap.Duration("duration", duration),
	)

	return patient, nil
}

// SavePatient saves a patient to the database
func (r *PatientRepository) SavePatient(ctx context.Context, patient *entity.Patient) (string, error) {
	// Use repository logger
	log := r.logger

	// Input validation
	if patient == nil {
		return "", errors.New(errors.InvalidArgument, "patient cannot be nil")
	}

	// Generate ID if not provided
	if patient.ID == "" {
		patient.ID = fmt.Sprintf("patient-%d", time.Now().UnixNano())
	}

	log.Debug("Saving patient", zap.String("id", patient.ID))

	// Record start time for metrics
	startTime := time.Now()

	result, err := r.conn.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (interface{}, error) {
		// First check if patient exists
		query := `
			MATCH (p:Patient {id: $id})
			RETURN p
		`
		result, err := tx.Run(ctx, query, map[string]interface{}{
			"id": patient.ID,
		})
		if err != nil {
			return nil, errors.Wrap(err, errors.Internal, "failed to execute query")
		}

		exists := result.Next(ctx)

		var createQuery string
		if exists {
			// Update existing patient
			createQuery = `
				MATCH (p:Patient {id: $id})
				SET p.name = $name, p.age = $age
				RETURN p.id
			`
		} else {
			// Create new patient
			createQuery = `
				CREATE (p:Patient {id: $id, name: $name, age: $age})
				RETURN p.id
			`
		}

		createResult, err := tx.Run(ctx, createQuery, map[string]interface{}{
			"id":   patient.ID,
			"name": patient.Name,
			"age":  patient.Age,
		})
		if err != nil {
			return nil, errors.Wrap(err, errors.Internal, "failed to execute query")
		}

		if createResult.Next(ctx) {
			record := createResult.Record()
			id, ok := record.Get("p.id")
			if !ok {
				return nil, errors.New(errors.Internal, "patient ID not found in record")
			}

			return id, nil
		}

		return nil, errors.New(errors.Internal, "failed to save patient")
	})

	// Record metrics
	duration := time.Since(startTime)
	metrics.RecordRepositoryOperation("patient", "SavePatient", duration, err)

	if err != nil {
		log.Error("Failed to save patient",
			zap.String("id", patient.ID),
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return "", err
	}

	id, ok := result.(string)
	if !ok {
		err = errors.New(errors.Internal, "failed to cast result to string")
		log.Error("Failed to cast result",
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return "", err
	}

	log.Info("Successfully saved patient",
		zap.String("id", id),
		zap.Duration("duration", duration),
	)

	return id, nil
}

// Neo4jRepository implements meta stats fetching for conversation
type Neo4jRepository struct {
	conn   *Connection
	logger *zap.Logger
}

func NewNeo4jRepository(conn *Connection, logger *zap.Logger) *Neo4jRepository {
	return &Neo4jRepository{
		conn:   conn,
		logger: logger,
	}
}

// FetchMetaStats runs APOC meta stats or similar query
func (r *Neo4jRepository) FetchMetaStats(ctx context.Context) (map[string]interface{}, error) {
	r.logger.Info("Fetching Neo4j meta stats")
	result, err := r.conn.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (interface{}, error) {
		query := "CALL apoc.meta.stats() YIELD labels, relTypes, propertyKeys, stats RETURN labels, relTypes, propertyKeys, stats"
		res, err := tx.Run(ctx, query, nil)
		if err != nil {
			return nil, err
		}
		if res.Next(ctx) {
			record := res.Record()
			labels, _ := record.Get("labels")
			relTypes, _ := record.Get("relTypes")
			propertyKeys, _ := record.Get("propertyKeys")
			stats, _ := record.Get("stats")
			meta := map[string]interface{}{
				"labels":       labels,
				"relTypes":     relTypes,
				"propertyKeys": propertyKeys,
				"stats":        stats,
			}
			return meta, nil
		}
		return nil, fmt.Errorf("no meta stats found")
	})
	if err != nil {
		return nil, err
	}
	meta, ok := result.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("failed to cast meta stats")
	}
	return meta, nil
}
