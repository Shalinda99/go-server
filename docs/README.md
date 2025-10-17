# FHIR Neo4j Loader

A Go gRPC service for loading FHIR (Fast Healthcare Interoperability Resources) data into a Neo4j graph database.

## Overview

The FHIR Neo4j Loader is a high-performance, scalable service that allows you to store, retrieve, and query FHIR resources using Neo4j's graph database capabilities. It provides a gRPC API for interacting with FHIR resources, with a focus on the Patient resource in the current implementation.

## Features

- **gRPC API**: High-performance API for FHIR resource operations
- **Neo4j Integration**: Stores FHIR resources in Neo4j graph database
- **Validation**: Validates FHIR resources before storage
- **Error Handling**: Comprehensive error handling with domain-specific error types
- **Logging**: Structured logging with context information
- **Metrics**: Performance and operation metrics for monitoring
- **Configurability**: Flexible configuration options

## Project Structure

The project follows a standardized Go project structure with clear separation of concerns:

```
/
├── api/                    # API definitions
│   └── proto/              # Protocol buffer definitions
│
├── cmd/                    # Command-line applications
│   └── server/             # gRPC server entry point
│
├── config/                 # Configuration
│
├── domain/                 # Domain models and interfaces
│   ├── entity/             # Domain entities
│   ├── repository/         # Repository interfaces
│   └── service/            # Service interfaces
│
├── infrastructure/         # Infrastructure implementations
│   ├── grpc/               # gRPC server implementation
│   └── persistence/        # Database implementations
│
├── internal/               # Internal application code
│   └── app/                # Application services
│
├── pkg/                    # Public libraries
│   ├── errors/             # Error handling utilities
│   ├── logger/             # Logging utilities
│   ├── metrics/            # Metrics utilities
│   └── validator/          # Validation utilities
│
├── docs/                   # Documentation
```

## Getting Started

### Prerequisites

- Go 1.18 or higher
- Neo4j 4.4 or higher
- Protocol Buffers compiler (protoc)

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/example/goserver.git
   cd goserver
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Build the application:
   ```bash
   go build -o goserver ./cmd/server
   ```

### Configuration

The application is configured using a YAML file located at `config/config.yaml`. You can override configuration settings using environment variables.

Example configuration:

```yaml
# Neo4j Configuration
neo4j:
  uri: "bolt://localhost:7687"
  username: "neo4j"
  password: "password"
  database: "neo4j"

# Server Configuration
server:
  grpc:
    port: 50051
  rest:
    enabled: false
    port: 8080

# Logging Configuration
log:
  level: "info"  # debug, info, warn, error
  format: "json" # json, console
```

### Running the Service

```bash
./goserver
```

## API Usage

The service provides a gRPC API for interacting with FHIR resources. You can use any gRPC client to interact with the service.

### Example: Creating a Patient

```go
// Connect to the gRPC server
conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
if err != nil {
    log.Fatalf("Failed to connect: %v", err)
}
defer conn.Close()

// Create a client
client := fhir.NewFHIRServiceClient(conn)

// Create a patient
patient := &fhir.Patient{
    ResourceType: "Patient",
    Active: true,
    Name: []*fhir.HumanName{
        {
            Use: "official",
            Family: "Smith",
            Given: []string{"John"},
        },
    },
    Gender: "male",
    BirthDate: "1970-01-01",
}

resp, err := client.CreatePatient(context.Background(), &fhir.CreatePatientRequest{
    Patient: patient,
})
if err != nil {
    log.Fatalf("Failed to create patient: %v", err)
}

fmt.Printf("Created patient with ID: %s\n", resp.Id)
```

### Example: Retrieving a Patient

```go
resp, err := client.GetPatient(context.Background(), &fhir.GetPatientRequest{
    Id: "123",
})
if err != nil {
    log.Fatalf("Failed to get patient: %v", err)
}

fmt.Printf("Retrieved patient: %+v\n", resp.Patient)
```

## Error Handling

The service uses domain-specific error types that are mapped to appropriate gRPC status codes:

- `NotFound`: When a requested resource doesn't exist (gRPC code: NOT_FOUND)
- `InvalidArgument`: When the request contains invalid arguments (gRPC code: INVALID_ARGUMENT)
- `AlreadyExists`: When trying to create a resource that already exists (gRPC code: ALREADY_EXISTS)
- `Internal`: For internal server errors (gRPC code: INTERNAL)

## Logging

The service uses structured logging with contextual information:

```go
logger.Info("Creating patient",
    zap.String("id", "123"),
    zap.String("name", "John Smith"),
)
```

## Metrics

The service collects metrics for monitoring:

- Operation counts
- Operation durations
- Error counts
- Database connection counts

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the LICENSE file for details.