package handler

import (
	"context"

	"github.com/example/goserver/api/proto/v1"
	"github.com/example/goserver/internal/domain/entity"
	"github.com/example/goserver/internal/domain/service"
	"go.uber.org/zap"
)

// FHIRHandler implements the gRPC FHIRService
type FHIRHandler struct {
	fhir_v1.UnimplementedFHIRServiceServer
	patientService service.PatientService
	logger         *zap.Logger
}

// NewFHIRHandler creates a new FHIR handler
func NewFHIRHandler(patientService service.PatientService, logger *zap.Logger) *FHIRHandler {
	if logger == nil {
		var err error
		logger, err = zap.NewProduction()
		if err != nil {
			panic("failed to create logger")
		}
	}
	return &FHIRHandler{
		patientService: patientService,
		logger:         logger,
	}
}

// GetPatient retrieves a patient by ID
func (h *FHIRHandler) GetPatient(ctx context.Context, req *fhir_v1.GetPatientRequest) (*fhir_v1.GetPatientResponse, error) {
	h.logger.Info("GetPatient request received", zap.String("id", req.Id))

	// Call the service to get the patient
	patient, err := h.patientService.GetPatient(ctx, req.Id)
	if err != nil {
		h.logger.Error("Failed to get patient", zap.String("id", req.Id), zap.Error(err))
		return &fhir_v1.GetPatientResponse{
			Error: err.Error(),
		}, nil
	}

	// Convert domain entity to protobuf message
	protoPatient := &fhir_v1.Patient{
		Id:   patient.ID,
		Name: patient.Name,
		Age:  int32(patient.Age),
	}

	return &fhir_v1.GetPatientResponse{
		Patient: protoPatient,
	}, nil
}

// SavePatient saves a patient to the database
func (h *FHIRHandler) SavePatient(ctx context.Context, req *fhir_v1.SavePatientRequest) (*fhir_v1.SavePatientResponse, error) {
	h.logger.Info("SavePatient request received")

	if req.Patient == nil {
		return &fhir_v1.SavePatientResponse{
			Error: "patient cannot be nil",
		}, nil
	}

	// Convert protobuf message to domain entity
	patient := &entity.Patient{
		ID:   req.Patient.Id,
		Name: req.Patient.Name,
		Age:  int(req.Patient.Age),
	}

	// Call the service to save the patient
	id, err := h.patientService.SavePatient(ctx, patient)
	if err != nil {
		h.logger.Error("Failed to save patient", zap.Error(err))
		return &fhir_v1.SavePatientResponse{
			Error: err.Error(),
		}, nil
	}

	return &fhir_v1.SavePatientResponse{
		Id: id,
	}, nil
}

// StartConversation starts a conversation for a patient
//func (h *FHIRHandler) StartConversation(ctx context.Context, req *fhir_v1.StartConversationRequest) (*fhir_v1.StartConversationResponse, error) {
//	h.logger.Info("StartConversation request received", zap.String("sessionID", req.SessionId), zap.String("patientID", req.PatientId))
//
//	// Call the service to start the conversation
//	response, err := h.patientService.StartConversation(ctx, req.SessionId, req.PatientId)
//	if err != nil {
//		h.logger.Error("StartConversation failed", zap.Error(err))
//		return &fhir_v1.StartConversationResponse{
//			Response: fmt.Sprintf("Failed: %v", err),
//		}, nil
//	}
//
//	// --- Gemini API Call ---
//	// Replace with your actual Gemini API endpoint and key
//	geminiAPIKey := "AIzaSyDsGrRlO7HAzAflMcoBXc01tWaD-c2lWOM"
//	geminiEndpoint := "https://generativelanguage.googleapis.com/v1beta/models/gemini-pro:generateContent?key=" + geminiAPIKey
//
//	// Prepare request payload
//	payload := map[string]interface{}{
//		"contents": []map[string]interface{}{
//			{
//				"parts": []map[string]interface{}{
//					{
//						"text": response,
//					},
//				},
//			},
//		},
//	}
//	payloadBytes, _ := json.Marshal(payload)
//
//	reqGemini, err := http.NewRequestWithContext(ctx, "POST", geminiEndpoint, bytes.NewBuffer(payloadBytes))
//	if err != nil {
//		h.logger.Error("Failed to create Gemini API request", zap.Error(err))
//		return &fhir_v1.StartConversationResponse{
//			Response: "Failed to create Gemini API request",
//		}, nil
//	}
//	reqGemini.Header.Set("Content-Type", "application/json")
//
//	client := &http.Client{}
//	respGemini, err := client.Do(reqGemini)
//	if err != nil {
//		h.logger.Error("Failed to call Gemini API", zap.Error(err))
//		return &fhir_v1.StartConversationResponse{
//			Response: "Failed to call Gemini API",
//		}, nil
//	}
//	defer respGemini.Body.Close()
//
//	body, err := ioutil.ReadAll(respGemini.Body)
//	if err != nil {
//		h.logger.Error("Failed to read Gemini API response", zap.Error(err))
//		return &fhir_v1.StartConversationResponse{
//			Response: "Failed to read Gemini API response",
//		}, nil
//	}
//
//	// Optionally parse the Gemini response if needed
//	var geminiResp map[string]interface{}
//	_ = json.Unmarshal(body, &geminiResp)
//
//	// Return Gemini response as the API response
//	return &fhir_v1.StartConversationResponse{
//		Response: string(body),
//	}, nil
//}
