# Neo4j Guide for FHIR Neo4j Loader

This guide provides basic instructions for setting up and using Neo4j with the FHIR Neo4j Loader application.

## Table of Contents

1. [Introduction](#introduction)
2. [Installation](#installation)
3. [Configuration](#configuration)
4. [Accessing Neo4j Browser](#accessing-neo4j-browser)
5. [Basic Cypher Queries](#basic-cypher-queries)
6. [Viewing Patient Data](#viewing-patient-data)
7. [Troubleshooting](#troubleshooting)

## Introduction

Neo4j is a graph database that stores data in nodes and relationships, making it ideal for representing complex healthcare data like FHIR resources. The FHIR Neo4j Loader application uses Neo4j to store and retrieve patient data.

## Installation

### Docker (Recommended)

The easiest way to get started with Neo4j is using Docker:

```bash
docker run \
    --name neo4j \
    -p 7474:7474 -p 7687:7687 \
    -e NEO4J_AUTH=neo4j/password \
    -e NEO4J_ACCEPT_LICENSE_AGREEMENT=yes \
    neo4j:latest
```

This command starts a Neo4j container with the following configuration:
- Username: `neo4j`
- Password: `password`
- HTTP port: 7474 (for Neo4j Browser)
- Bolt port: 7687 (for application connections)

### Native Installation

Alternatively, you can install Neo4j directly on your system:

1. Download Neo4j from the [official website](https://neo4j.com/download/)
2. Follow the installation instructions for your operating system
3. Start the Neo4j server

## Configuration

The FHIR Neo4j Loader application connects to Neo4j using the configuration in `config/config.yaml`. Make sure the Neo4j connection details match your setup:

```yaml
neo4j:
  uri: "bolt://localhost:7687"
  username: "neo4j"
  password: "password"
  database: "neo4j"
```

Update these values if you've changed the default Neo4j configuration.

## Accessing Neo4j Browser

Neo4j Browser is a web-based interface for interacting with your Neo4j database:

1. Open a web browser and navigate to `http://localhost:7474`
2. Log in with your Neo4j credentials (default: username `neo4j`, password `password`)
3. You'll see the Neo4j Browser interface where you can run Cypher queries and visualize data

## Basic Cypher Queries

Cypher is Neo4j's query language. Here are some basic queries to get you started:

### View all nodes

```cypher
MATCH (n) RETURN n LIMIT 100
```

### View all Patient nodes

```cypher
MATCH (p:Patient) RETURN p LIMIT 100
```

### Find a specific Patient by ID

```cypher
MATCH (p:Patient {id: "patient-001"}) RETURN p
```

### Count all Patients

```cypher
MATCH (p:Patient) RETURN count(p)
```

## Viewing Patient Data

After using the FHIR Neo4j Loader to save patients, you can view the data in Neo4j Browser:

1. Open Neo4j Browser at `http://localhost:7474`
2. Run the following query to see all patients:

```cypher
MATCH (p:Patient) RETURN p
```

3. Click on a node in the graph view to see its properties
4. To see a specific patient, use:

```cypher
MATCH (p:Patient {id: "patient-001"}) RETURN p
```

## Troubleshooting

### Common Issues

1. **Connection Refused**:
   - Make sure Neo4j is running
   - Check if the ports (7474 for HTTP, 7687 for Bolt) are accessible
   - Verify firewall settings

2. **Authentication Failed**:
   - Check your username and password
   - For a fresh installation, you might need to change the default password

3. **Database Not Found**:
   - Verify that you're using the correct database name (default is "neo4j")

### Checking Neo4j Logs

If you're running Neo4j in Docker, you can check the logs with:

```bash
docker logs neo4j
```

For native installations, check the logs in the Neo4j installation directory under `logs/`.

### Resetting Neo4j

If you want to start fresh, you can reset your Neo4j database:

1. In Neo4j Browser, run:

```cypher
MATCH (n) DETACH DELETE n
```

This will delete all nodes and relationships in the database.

2. Alternatively, if using Docker, you can remove and recreate the container:

```bash
docker stop neo4j
docker rm neo4j
# Then run the docker run command from the Installation section
```