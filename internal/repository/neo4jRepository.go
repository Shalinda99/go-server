// // package neo4jinternal/repository/neo4j/patient_repository.go
package repository

//
//import (
//	"context"
//	"fmt"
//	"github.com/example/goserver/internal/domain/entity"
//	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
//)
//
//type PatientRepository struct {
//	conn neo4j.Driver
//}
//
//func NewPatientRepository(conn neo4j.Driver) *PatientRepository {
//	return &PatientRepository{conn: conn}
//}
//
//func (r *PatientRepository) Create(ctx context.Context, patient *entity.Patient) (string, error) {
//	session := r.conn.NewSession(neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
//	defer session.Close()
//
//	// Extract first name and last name from the Name field
//	firstName := ""
//	lastName := ""
//	if len(patient.Name) > 0 {
//		if len(patient.Name[0].Given) > 0 {
//			firstName = patient.Name[0].Given[0]
//		}
//		lastName = patient.Name[0].Family
//	}
//
//	query := `CREATE (p:Patient {id: $id, first_name: $first_name, last_name: $last_name, gender: $gender, birth_date: $birth_date}) RETURN p.id`
//	parameters := map[string]interface{}{
//		"id":         patient.ID,
//		"first_name": firstName,
//		"last_name":  lastName,
//		"gender":     patient.Gender,
//		"birth_date": patient.BirthDate,
//	}
//
//	result, err := session.WriteTransaction(func(tx neo4j.Transaction) (any, error) {
//		res, err := tx.Run(query, parameters)
//		if err != nil {
//			return nil, err
//		}
//		if res.Next() {
//			return res.Record().Values[0].(string), nil
//		}
//		return nil, res.Err()
//	})
//	if err != nil {
//		return "", err
//	}
//
//	return result.(string), nil
//}
//
//func (r *PatientRepository) GetByID(ctx context.Context, id string) (*entity.Patient, error) {
//	session := r.conn.NewSession(neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
//	defer session.Close()
//
//	query := `MATCH (p:Patient {id: $id}) RETURN p`
//	parameters := map[string]interface{}{"id": id}
//
//	result, err := session.ReadTransaction(func(tx neo4j.Transaction) (any, error) {
//		res, err := tx.Run(query, parameters)
//		if err != nil {
//			return nil, err
//		}
//
//		if res.Next() {
//			node := res.Record().Values[0].(neo4j.Node)
//			firstName := ""
//			lastName := ""
//			if node.Props["first_name"] != nil {
//				firstName = node.Props["first_name"].(string)
//			}
//			if node.Props["last_name"] != nil {
//				lastName = node.Props["last_name"].(string)
//			}
//
//			// Create a patient with the Name field properly set
//			patient := &entity.Patient{
//				ID:        node.Props["id"].(string),
//				Gender:    node.Props["gender"].(string),
//				BirthDate: node.Props["birth_date"].(string),
//				Name: []entity.Name{
//					{
//						Family: lastName,
//						Given:  []string{firstName},
//					},
//				},
//			}
//			return patient, nil
//		}
//		return nil, fmt.Errorf("patient not found")
//	})
//	if err != nil {
//		return nil, err
//	}
//
//	return result.(*entity.Patient), nil
//}
//
//func (r *PatientRepository) Update(ctx context.Context, patient *entity.Patient) error {
//	session := r.conn.NewSession(neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
//	defer session.Close()
//
//	// Extract first name and last name from the Name field
//	firstName := ""
//	lastName := ""
//	if len(patient.Name) > 0 {
//		if len(patient.Name[0].Given) > 0 {
//			firstName = patient.Name[0].Given[0]
//		}
//		lastName = patient.Name[0].Family
//	}
//
//	query := `
//		MATCH (p:Patient {id: $id})
//		SET p.first_name = $first_name,
//			p.last_name = $last_name,
//			p.gender = $gender,
//			p.birth_date = $birth_date
//		RETURN p.id
//	`
//	parameters := map[string]interface{}{
//		"id":         patient.ID,
//		"first_name": firstName,
//		"last_name":  lastName,
//		"gender":     patient.Gender,
//		"birth_date": patient.BirthDate,
//	}
//
//	_, err := session.WriteTransaction(func(tx neo4j.Transaction) (any, error) {
//		res, err := tx.Run(query, parameters)
//		if err != nil {
//			return nil, err
//		}
//
//		if !res.Next() {
//			return nil, fmt.Errorf("patient not found")
//		}
//
//		return res.Record().Values[0].(string), nil
//	})
//
//	return err
//}
//
//func (r *PatientRepository) Delete(ctx context.Context, id string) error {
//	session := r.conn.NewSession(neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
//	defer session.Close()
//
//	query := `MATCH (p:Patient {id: $id}) DELETE p RETURN count(p) as count`
//	parameters := map[string]interface{}{"id": id}
//
//	result, err := session.WriteTransaction(func(tx neo4j.Transaction) (any, error) {
//		res, err := tx.Run(query, parameters)
//		if err != nil {
//			return nil, err
//		}
//
//		if res.Next() {
//			count := res.Record().Values[0].(int64)
//			if count == 0 {
//				return nil, fmt.Errorf("patient not found")
//			}
//			return count, nil
//		}
//
//		return nil, res.Err()
//	})
//
//	if err != nil {
//		return err
//	}
//
//	if result.(int64) == 0 {
//		return fmt.Errorf("patient not found")
//	}
//
//	return nil
//}
