# gRPC API Guide with Postman

This guide provides instructions for testing and using the gRPC API of the FHIR Neo4j Loader application with Postman. It covers the available endpoints with detailed request and response examples.

## Table of Contents

1. [Introduction](#introduction)
2. [Prerequisites](#prerequisites)
3. [Setting Up Postman for gRPC](#setting-up-postman-for-grpc)
4. [Running the Server](#running-the-server)
5. [Patient Resource Operations](#patient-resource-operations)
   - [Save a Patient](#save-a-patient)
   - [Get a Patient](#get-a-patient)
6. [Troubleshooting](#troubleshooting)

## Introduction

The FHIR Neo4j Loader application provides a gRPC API for performing operations on FHIR resources, specifically Patient resources. gRPC is a high-performance, open-source universal RPC framework developed by Google. Unlike traditional REST APIs that use HTTP/1.1 and JSON, gRPC uses HTTP/2 and Protocol Buffers (protobuf) for efficient communication.

Postman now supports gRPC, making it easier to test and interact with gRPC services without writing code or using command-line tools.

## Prerequisites

Before you begin, make sure you have the following:

- The FHIR Neo4j Loader application installed and configured
- Neo4j database running and accessible
- [Postman](https://www.postman.com/downloads/) installed (version 10.0 or later that supports gRPC)
- Basic understanding of FHIR resources, particularly the Patient resource

## Setting Up Postman for gRPC

1. **Open Postman** and create a new request:
   - Click on the "+" tab or use the "New" button
   - Select "gRPC Request"

2. **Enter the server URL**:
   - Server URL: `localhost:50051` (or the appropriate host and port where your server is running)
   - Click "Connect"

3. **Import the proto file**:
   - Click on "Import a .proto file" or "Import .proto files" button
   - Select the file at `api/proto/v1/fhir.proto`
   - Click "Import"

4. **Select a method**:
   - After importing, you should see the available methods from the FHIRService
   - The dropdown will show the available methods: SavePatient and GetPatient

## Running the Server

1. **Start the Neo4j database** if it's not already running.

2. **Start the FHIR Neo4j Loader application**:

```bash
cd /path/to/goserver
go run cmd/server/main.go
```

Alternatively, you can use the pre-built binary:

```bash
cd /path/to/goserver
bin/server
```

The server should start and listen for gRPC requests on port 50051 (default).

## Patient Resource Operations

### Save a Patient

Saves a patient to the Neo4j database. If a patient with the same ID already exists, it will be updated.

1. **Select the `SavePatient` method** from the dropdown.

2. **In the "Message" tab, enter a request payload** like this:

```json
{
  "patient": {
    "id": "patient-001",
    "name": "John Doe",
    "age": 30
  }
}
```

3. **Click "Invoke"** to send the request.

4. **Expected Response**:

```json
{
  "id": "patient-001",
  "error": ""
}
```

If successful, the response will contain the ID of the saved patient. If there's an error, the "error" field will contain an error message.

### Get a Patient

Retrieves a patient by ID from the Neo4j database.

1. **Select the `GetPatient` method** from the dropdown.

2. **In the "Message" tab, enter a request payload** with the ID of the patient you want to retrieve:

```json
{
  "id": "patient-001"
}
```

3. **Click "Invoke"** to send the request.

4. **Expected Response**:

```json
{
  "patient": {
    "id": "patient-001",
    "name": "John Doe",
    "age": 30
  },
  "error": ""
}
```

If the patient is found, the response will contain the patient data. If not found or there's an error, the "error" field will contain an error message.

## Troubleshooting

### Common Issues

1. **Connection Refused**:
   - Make sure the server is running and listening on the expected port.
   - Check if there's a firewall blocking the connection.
   - Verify the server URL in Postman (e.g., `localhost:50051`).

2. **Method Not Found**:
   - Ensure you're using the correct method name.
   - Verify that the proto file was imported correctly.
   - Check if you're using the right version of the proto file.

3. **Invalid Argument**:
   - Check that your request payload matches the expected format defined in the proto file.
   - Ensure all required fields are provided.
   - Verify data types (e.g., strings for IDs, integers for age).

4. **Not Found**:
   - When trying to get a patient, make sure the ID exists in the database.
   - Check if the ID format is correct.

5. **Internal Error**:
   - Check the server logs for more detailed error messages.
   - Verify that the Neo4j database is running and accessible.

### Debugging in Postman

1. **View Raw Request and Response**:
   - In Postman, click on the "Console" button in the bottom left corner.
   - This will show you the raw request and response data, which can be helpful for debugging.

2. **Check Response Metadata**:
   - The response in Postman includes metadata like status codes and headers.
   - This information can provide clues about what went wrong.

3. **Inspect Proto Definitions**:
   - You can view the imported proto definitions in Postman by clicking on the "Proto Definitions" button.
   - This can help you understand the expected request and response formats.