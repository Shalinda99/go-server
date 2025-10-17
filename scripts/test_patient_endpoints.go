package main

import (
	"context"
	"fmt"
	"log"
	"time"

	fhir_v1 "github.com/example/goserver/api/proto/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Set up a connection to the server
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Create a client
	client := fhir_v1.NewFHIRServiceClient(conn)

	// Set timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Test SavePatient
	fmt.Println("Testing SavePatient endpoint...")
	saveResp, err := client.SavePatient(ctx, &fhir_v1.SavePatientRequest{
		Patient: &fhir_v1.Patient{
			Id:   "patient-001",
			Name: "John Doe",
			Age:  30,
		},
	})
	if err != nil {
		log.Fatalf("SavePatient failed: %v", err)
	}
	fmt.Printf("SavePatient response: %+v\n", saveResp)

	// Test GetPatient
	fmt.Println("\nTesting GetPatient endpoint...")
	getResp, err := client.GetPatient(ctx, &fhir_v1.GetPatientRequest{
		Id: "patient-001",
	})
	if err != nil {
		log.Fatalf("GetPatient failed: %v", err)
	}
	fmt.Printf("GetPatient response: %+v\n", getResp)

	if getResp.Error != "" {
		fmt.Printf("Error: %s\n", getResp.Error)
	} else {
		fmt.Printf("Patient: ID=%s, Name=%s, Age=%d\n",
			getResp.Patient.Id,
			getResp.Patient.Name,
			getResp.Patient.Age)
	}
}
