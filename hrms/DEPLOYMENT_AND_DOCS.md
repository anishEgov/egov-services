# eGov HRMS - Database Migrations, Deployment & Documentation

This document contains database migrations, Docker configuration, Makefile, README, and curl testing commands.

---

## Database Migrations

### db/migrations/001_initial_schema.up.sql

```sql
-- Create employee table
CREATE TABLE IF NOT EXISTS eg_hrms_employee (
    id BIGSERIAL NOT NULL,
    uuid VARCHAR(1024) PRIMARY KEY,
    code VARCHAR(250),
    tenantid VARCHAR(250) NOT NULL,
    employeestatus VARCHAR(250),
    employeetype VARCHAR(250),
    dateofappointment BIGINT,
    active BOOLEAN DEFAULT TRUE,
    reactivateemployee BOOLEAN DEFAULT FALSE,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT,
    UNIQUE (code, tenantid)
);

CREATE INDEX idx_employee_code ON eg_hrms_employee(code);
CREATE INDEX idx_employee_tenant ON eg_hrms_employee(tenantid);
CREATE INDEX idx_employee_active ON eg_hrms_employee(active);

-- Create assignment table
CREATE TABLE IF NOT EXISTS eg_hrms_assignment (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    position BIGINT,
    department VARCHAR(250),
    designation VARCHAR(250),
    fromdate BIGINT,
    todate BIGINT,
    govtordernumber VARCHAR(250),
    reportingto VARCHAR(250),
    ishod BOOLEAN DEFAULT FALSE,
    iscurrentassignment BOOLEAN DEFAULT FALSE,
    tenantid VARCHAR(250) NOT NULL,
    isactive BOOLEAN DEFAULT TRUE,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT,
    CONSTRAINT chk_assignment_dates CHECK (fromdate IS NULL OR todate IS NULL OR fromdate <= todate)
);

CREATE INDEX idx_assignment_employee ON eg_hrms_assignment(employeeid);
CREATE INDEX idx_assignment_department ON eg_hrms_assignment(department);
CREATE INDEX idx_assignment_designation ON eg_hrms_assignment(designation);
CREATE INDEX idx_assignment_position ON eg_hrms_assignment(position);

-- Create jurisdiction table
CREATE TABLE IF NOT EXISTS eg_hrms_jurisdiction (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    hierarchy VARCHAR(250) NOT NULL,
    boundarytype VARCHAR(250) NOT NULL,
    boundary VARCHAR(250) NOT NULL,
    tenantid VARCHAR(250) NOT NULL,
    isactive BOOLEAN DEFAULT TRUE,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_jurisdiction_employee ON eg_hrms_jurisdiction(employeeid);

-- Create service history table
CREATE TABLE IF NOT EXISTS eg_hrms_servicehistory (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    servicestatus VARCHAR(250),
    servicefrom BIGINT,
    serviceto BIGINT,
    ordernumber VARCHAR(250),
    iscurrentposition BOOLEAN DEFAULT FALSE,
    location VARCHAR(250),
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_servicehistory_employee ON eg_hrms_servicehistory(employeeid);

-- Create educational details table
CREATE TABLE IF NOT EXISTS eg_hrms_educationaldetails (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    qualification VARCHAR(250),
    stream VARCHAR(250),
    yearofpassing BIGINT,
    university VARCHAR(250),
    remarks VARCHAR(250),
    isactive BOOLEAN DEFAULT TRUE,
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_education_employee ON eg_hrms_educationaldetails(employeeid);

-- Create departmental tests table
CREATE TABLE IF NOT EXISTS eg_hrms_departmentaltests (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    test VARCHAR(250),
    yearofpassing BIGINT,
    remarks VARCHAR(250),
    isactive BOOLEAN DEFAULT TRUE,
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_tests_employee ON eg_hrms_departmentaltests(employeeid);

-- Create employee documents table
CREATE TABLE IF NOT EXISTS eg_hrms_empdocuments (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    documentid VARCHAR(250) NOT NULL,
    documentname VARCHAR(250),
    referencetype VARCHAR(250),
    referenceid VARCHAR(250) NOT NULL,
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_documents_employee ON eg_hrms_empdocuments(employeeid);

-- Create deactivation details table
CREATE TABLE IF NOT EXISTS eg_hrms_deactivationdetails (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    reasonfordeactivation VARCHAR(250),
    effectivefrom BIGINT,
    ordernumber VARCHAR(250),
    remarks VARCHAR(250),
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_deactivation_employee ON eg_hrms_deactivationdetails(employeeid);

-- Create reactivation details table
CREATE TABLE IF NOT EXISTS eg_hrms_reactivationdetails (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    reasonforreactivation VARCHAR(250),
    effectivefrom BIGINT,
    ordernumber VARCHAR(250),
    remarks VARCHAR(250),
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_reactivation_employee ON eg_hrms_reactivationdetails(employeeid);

-- Create sequence for position IDs
CREATE SEQUENCE IF NOT EXISTS EG_HRMS_POSITION START WITH 1 INCREMENT BY 1;
```

### db/migrations/001_initial_schema.down.sql

```sql
DROP TABLE IF EXISTS eg_hrms_reactivationdetails CASCADE;
DROP TABLE IF EXISTS eg_hrms_deactivationdetails CASCADE;
DROP TABLE IF EXISTS eg_hrms_empdocuments CASCADE;
DROP TABLE IF EXISTS eg_hrms_departmentaltests CASCADE;
DROP TABLE IF EXISTS eg_hrms_educationaldetails CASCADE;
DROP TABLE IF EXISTS eg_hrms_servicehistory CASCADE;
DROP TABLE IF EXISTS eg_hrms_jurisdiction CASCADE;
DROP TABLE IF EXISTS eg_hrms_assignment CASCADE;
DROP TABLE IF EXISTS eg_hrms_employee CASCADE;
DROP SEQUENCE IF EXISTS EG_HRMS_POSITION;
```

### db/migrate.sh

```bash
#!/bin/bash

# Database migration script for eGov HRMS

set -e

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${DB_NAME:-egov_hrms}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-postgres}"

MIGRATIONS_DIR="./migrations"

echo "Running database migrations for eGov HRMS..."
echo "Database: ${DB_HOST}:${DB_PORT}/${DB_NAME}"

export PGPASSWORD="${DB_PASSWORD}"

# Check if database exists
if ! psql -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -lqt | cut -d \| -f 1 | grep -qw "${DB_NAME}"; then
    echo "Database ${DB_NAME} does not exist. Creating..."
    createdb -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" "${DB_NAME}"
fi

# Run migrations
for migration in ${MIGRATIONS_DIR}/*.up.sql; do
    echo "Applying migration: $(basename ${migration})"
    psql -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d "${DB_NAME}" -f "${migration}"
done

echo "Database migrations completed successfully!"
```

### db/README.md

```markdown
# Database Migrations

This directory contains database migration scripts for eGov HRMS.

## Running Migrations

### Using migrate.sh

```bash
chmod +x db/migrate.sh
./db/migrate.sh
```

### Environment Variables

- `DB_HOST`: Database host (default: localhost)
- `DB_PORT`: Database port (default: 5432)
- `DB_NAME`: Database name (default: egov_hrms)
- `DB_USER`: Database user (default: postgres)
- `DB_PASSWORD`: Database password (default: postgres)

### Manual Migration

```bash
psql -h localhost -U postgres -d egov_hrms -f migrations/001_initial_schema.up.sql
```

## Rollback

To rollback migrations:

```bash
psql -h localhost -U postgres -d egov_hrms -f migrations/001_initial_schema.down.sql
```
```

---

## Deployment Files

### Dockerfile (pkg/Dockerfile)

```dockerfile
# Multi-stage build for eGov HRMS service

# Stage 1: Build
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git make

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/egov-hrms ./cmd/server

# Stage 2: Runtime
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/egov-hrms .

# Copy configuration
COPY config/config.yaml ./config/

# Expose port
EXPOSE 8080

# Run the application
CMD ["./egov-hrms"]
```

### db/Dockerfile

```dockerfile
# Database initialization container

FROM postgres:15-alpine

# Copy migration scripts
COPY migrations /docker-entrypoint-initdb.d/

# Copy migration shell script
COPY migrate.sh /usr/local/bin/
RUN chmod +x /usr/local/bin/migrate.sh

ENV POSTGRES_DB=egov_hrms
ENV POSTGRES_USER=postgres
ENV POSTGRES_PASSWORD=postgres
```

### docker-compose.yml

```yaml
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    container_name: egov-hrms-postgres
    environment:
      POSTGRES_DB: egov_hrms
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./db/migrations:/docker-entrypoint-initdb.d
    networks:
      - egov-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  kafka:
    image: confluentinc/cp-kafka:7.5.0
    container_name: egov-hrms-kafka
    depends_on:
      - zookeeper
    ports:
      - "9092:9092"
    environment:
      KAFKA_BROKER_ID: 1
      KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
      KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://localhost:9092
      KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
    networks:
      - egov-network

  zookeeper:
    image: confluentinc/cp-zookeeper:7.5.0
    container_name: egov-hrms-zookeeper
    ports:
      - "2181:2181"
    environment:
      ZOOKEEPER_CLIENT_PORT: 2181
      ZOOKEEPER_TICK_TIME: 2000
    networks:
      - egov-network

  egov-hrms:
    build:
      context: .
      dockerfile: pkg/Dockerfile
    container_name: egov-hrms-service
    depends_on:
      postgres:
        condition: service_healthy
      kafka:
        condition: service_started
    ports:
      - "8080:8080"
    environment:
      - DATABASE_HOST=postgres
      - DATABASE_PORT=5432
      - DATABASE_USER=postgres
      - DATABASE_PASSWORD=postgres
      - DATABASE_DBNAME=egov_hrms
      - KAFKA_BOOTSTRAP_SERVERS=kafka:9092
      - SERVER_PORT=8080
      - LOG_LEVEL=info
    networks:
      - egov-network
    restart: unless-stopped

volumes:
  postgres_data:

networks:
  egov-network:
    driver: bridge
```

### config/config.yaml

```yaml
server:
  port: 8080
  host: 0.0.0.0
  context_path: /egov-hrms
  environment: development
  read_timeout: 60
  write_timeout: 60
  idle_timeout: 120

database:
  host: localhost
  port: 5432
  user: postgres
  password: postgres
  dbname: egov_hrms
  sslmode: disable
  max_open_conns: 100
  max_idle_conns: 10
  conn_max_lifetime: 3600

kafka:
  bootstrap_servers: localhost:9092
  consumer_group: employee-group1
  topics:
    save_employee: save-hrms-employee
    update_employee: update-hrms-employee
    hrms_update: egov-hrms-update
    sms_notification: egov.core.notification.sms
    email_notification: hrms-send-email-notification
  producer:
    max_retries: 3
    required_acks: 1
    compression: snappy
  consumer:
    session_timeout: 10000
    auto_commit: true

services:
  user:
    host: https://dev.digit.org
    create_endpoint: /user/users/_createnovalidate
    update_endpoint: /user/users/_updatenovalidate
    search_endpoint: /user/v1/_search
    timeout: 30
  mdms:
    host: https://dev.digit.org
    search_endpoint: /egov-mdms-service/v1/_search
    timeout: 30
  idgen:
    host: https://dev.digit.org
    create_endpoint: /egov-idgen/id/_generate
    timeout: 30
  boundary:
    host: http://localhost:8081
    search_endpoint: /boundary-service/boundary/_search
    timeout: 30

hrms:
  default_pagination_limit: 200
  default_password_length: 8
  auto_generate_password: true
  password_special_chars: "@#$%"
  open_search_roles:
    - SUPERUSER
  user_service_qualifier: defaultUserService
  employee_app_link: https://digit.org/employee/user/login
  notification_enabled: true
  idgen_format: EMP-[city]-[SEQ_EG_HRMS_EMP_CODE]
  idgen_name: hrms.employeecode

multitenant:
  enabled: false
  parent_tenant_id: pb
  state_level_tenant_id: default
  state_level_tenant_length: 1
  state_schema_index_position: 0
```

### Makefile

```makefile
.PHONY: help build run test clean docker migrate swagger

# Variables
APP_NAME := egov-hrms
DOCKER_IMAGE := $(APP_NAME):latest
GO_FILES := $(shell find . -name '*.go' -type f)

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	@echo "Building $(APP_NAME)..."
	@go build -o bin/$(APP_NAME) ./cmd/server

run: ## Run the application
	@echo "Running $(APP_NAME)..."
	@go run ./cmd/server/main.go

test: ## Run tests
	@echo "Running tests..."
	@go test -v -cover ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...

lint: ## Lint code
	@echo "Linting code..."
	@golangci-lint run

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -f pkg/Dockerfile -t $(DOCKER_IMAGE) .

docker-run: ## Run Docker container
	@echo "Running Docker container..."
	@docker-compose up -d

docker-stop: ## Stop Docker containers
	@echo "Stopping Docker containers..."
	@docker-compose down

docker-logs: ## View Docker logs
	@docker-compose logs -f egov-hrms

migrate: ## Run database migrations
	@echo "Running database migrations..."
	@chmod +x db/migrate.sh
	@./db/migrate.sh

swagger: ## Generate Swagger documentation
	@echo "Generating Swagger documentation..."
	@swag init -g cmd/server/main.go -o docs

dev: ## Run in development mode
	@echo "Running in development mode..."
	@docker-compose up -d postgres kafka zookeeper
	@sleep 5
	@make migrate
	@make run

all: clean deps build test ## Build and test

.DEFAULT_GOAL := help
```

---

## Documentation

### README.md

```markdown
# eGov HRMS - Human Resource Management System (Go Implementation)

A comprehensive employee management service for the eGov DIGIT ecosystem, implemented in Go.

## Features

- ✅ Employee lifecycle management (Create, Update, Search, Deactivate, Reactivate)
- ✅ Assignment and jurisdiction management
- ✅ Service history tracking
- ✅ Educational qualifications and departmental tests
- ✅ Document management
- ✅ Integration with eGov ecosystem (User Service, MDMS, ID Gen)
- ✅ Kafka-based event-driven architecture
- ✅ Multi-tenancy support
- ✅ REST API with Swagger documentation
- ✅ Notification service (SMS & Email)

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin (HTTP), GORM (ORM)
- **Database**: PostgreSQL 15+
- **Message Broker**: Apache Kafka
- **API Documentation**: Swagger/OpenAPI
- **Containerization**: Docker & Docker Compose

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 15 or higher
- Apache Kafka
- Docker & Docker Compose (for containerized deployment)

## Quick Start

### 1. Clone the Repository

```bash
git clone https://github.com/egovernments/egov-hrms-go.git
cd egov-hrms-go
```

### 2. Install Dependencies

```bash
make deps
```

### 3. Set Up Environment

Create a `.env` file or use the provided `config/config.yaml`:

```bash
cp config/config.yaml.example config/config.yaml
# Edit config.yaml with your settings
```

### 4. Start Infrastructure (Database & Kafka)

```bash
docker-compose up -d postgres kafka zookeeper
```

### 5. Run Database Migrations

```bash
make migrate
```

### 6. Generate Swagger Documentation

```bash
make swagger
```

### 7. Run the Application

```bash
make run
```

The service will start on `http://localhost:8080`.

## Docker Deployment

### Build and Run with Docker Compose

```bash
make docker-build
make docker-run
```

This will start:
- PostgreSQL database
- Apache Kafka & Zookeeper
- eGov HRMS service

### Stop Services

```bash
make docker-stop
```

## API Endpoints

### Health Check

```bash
GET /health
```

### Employee Management

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/egov-hrms/employees/_create` | POST | Create employees |
| `/egov-hrms/employees/_update` | POST | Update employees |
| `/egov-hrms/employees/_search` | POST | Search employees |
| `/egov-hrms/employees/_count` | POST | Get employee count |

### Swagger Documentation

Access the interactive API documentation at:

```
http://localhost:8080/swagger/index.html
```

## Configuration

Configuration can be provided via:
1. YAML file (`config/config.yaml`)
2. Environment variables (takes precedence)

Key configuration sections:
- `server`: HTTP server settings
- `database`: PostgreSQL connection
- `kafka`: Kafka configuration
- `services`: External service URLs
- `hrms`: HRMS-specific settings

## Testing

### Run All Tests

```bash
make test
```

### Run Tests with Coverage

```bash
make test-coverage
```

Coverage report will be generated at `coverage.html`.

## Development

### Project Structure

```
egov-hrms/
├── cmd/server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── handlers/        # HTTP handlers
│   ├── kafka/           # Kafka producer/consumer
│   ├── middleware/      # HTTP middleware
│   ├── models/          # Domain models
│   ├── repository/      # Data access layer
│   ├── routes/          # Route definitions
│   ├── service/         # Business logic
│   └── validator/       # Request validation
├── db/
│   ├── migrations/      # Database migrations
│   └── migrate.sh       # Migration script
├── pkg/                 # Deployment files
├── docs/                # Swagger documentation
├── config/              # Configuration files
├── Makefile             # Build automation
└── docker-compose.yml   # Docker composition
```

### Adding New Features

1. Add models in `internal/models/`
2. Implement repository methods in `internal/repository/`
3. Implement business logic in `internal/service/`
4. Add HTTP handlers in `internal/handlers/`
5. Register routes in `internal/routes/`
6. Add validation in `internal/validator/`
7. Update Swagger docs: `make swagger`

## Troubleshooting

### Database Connection Issues

```bash
# Check if PostgreSQL is running
docker-compose ps postgres

# View logs
docker-compose logs postgres
```

### Kafka Issues

```bash
# Check Kafka status
docker-compose ps kafka

# View Kafka logs
docker-compose logs kafka
```

### Application Logs

```bash
# View application logs
docker-compose logs egov-hrms

# Follow logs
docker-compose logs -f egov-hrms
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the Apache License 2.0 - see the LICENSE file for details.

## Support

For issues and questions:
- GitHub Issues: https://github.com/egovernments/egov-hrms-go/issues
- DIGIT Community: https://www.digit.org/community

## Acknowledgments

- eGov Foundation
- DIGIT Platform Team
- Open source contributors
```

---

## Testing Guide with cURL Commands

### TESTING_GUIDE.md

```markdown
# eGov HRMS - API Testing Guide

This guide provides comprehensive testing commands using cURL and example payloads.

## Prerequisites

- Service running on `http://localhost:8080`
- `jq` installed for JSON formatting (optional)

## Test Data Setup

### 1. Create Employee

```bash
curl -X POST http://localhost:8080/egov-hrms/employees/_create \
  -H "Content-Type: application/json" \
  -d '{
  "RequestInfo": {
    "apiId": "hrms-api",
    "ver": "1.0",
    "ts": null,
    "action": "create",
    "msgId": "create-employee-001",
    "authToken": "dummy-token",
    "userInfo": {
      "id": 1,
      "uuid": "admin-uuid-001",
      "userName": "admin",
      "name": "System Admin",
      "type": "EMPLOYEE",
      "roles": [
        {
          "code": "SUPERUSER",
          "tenantId": "pb.amritsar"
        }
      ],
      "tenantId": "pb.amritsar"
    }
  },
  "Employees": [
    {
      "tenantId": "pb.amritsar",
      "employeeType": "PERMANENT",
      "employeeStatus": "EMPLOYED",
      "dateOfAppointment": 1609459200000,
      "jurisdictions": [
        {
          "hierarchy": "ADMIN",
          "boundary": "Zone-1",
          "boundaryType": "Zone",
          "tenantId": "pb.amritsar"
        }
      ],
      "assignments": [
        {
          "fromDate": 1609459200000,
          "designation": "ENGINEER",
          "department": "ENGINEERING",
          "isCurrentAssignment": true,
          "isHOD": false,
          "tenantId": "pb.amritsar"
        }
      ],
      "user": {
        "name": "John Doe",
        "mobileNumber": "9876543210",
        "emailId": "john.doe@example.com",
        "gender": "MALE",
        "dob": 631152000000,
        "type": "EMPLOYEE",
        "roles": [
          {
            "code": "EMPLOYEE",
            "tenantId": "pb.amritsar"
          }
        ],
        "tenantId": "pb.amritsar"
      }
    }
  ]
}'
```

### 2. Update Employee

```bash
curl -X POST http://localhost:8080/egov-hrms/employees/_update \
  -H "Content-Type: application/json" \
  -d '{
  "RequestInfo": {
    "apiId": "hrms-api",
    "ver": "1.0",
    "msgId": "update-employee-001",
    "userInfo": {
      "uuid": "admin-uuid-001",
      "userName": "admin",
      "tenantId": "pb.amritsar"
    }
  },
  "Employees": [
    {
      "uuid": "EMPLOYEE_UUID_HERE",
      "code": "EMP-PB-001",
      "tenantId": "pb.amritsar",
      "employeeType": "PERMANENT",
      "employeeStatus": "EMPLOYED",
      "dateOfAppointment": 1609459200000,
      "IsActive": true,
      "user": {
        "uuid": "USER_UUID_HERE",
        "userName": "EMP-PB-001",
        "name": "John Doe Updated",
        "mobileNumber": "9876543210",
        "emailId": "john.updated@example.com",
        "type": "EMPLOYEE",
        "tenantId": "pb.amritsar"
      }
    }
  ]
}'
```

### 3. Search Employees

#### Search by Tenant

```bash
curl -X POST "http://localhost:8080/egov-hrms/employees/_search?tenantId=pb.amritsar&limit=10&offset=0" \
  -H "Content-Type: application/json" \
  -d '{
  "RequestInfo": {
    "apiId": "hrms-api",
    "ver": "1.0",
    "userInfo": {
      "uuid": "admin-uuid-001",
      "tenantId": "pb.amritsar"
    }
  }
}'
```

#### Search by Employee Code

```bash
curl -X POST "http://localhost:8080/egov-hrms/employees/_search?codes=EMP-PB-001&tenantId=pb.amritsar" \
  -H "Content-Type: application/json" \
  -d '{
  "RequestInfo": {
    "apiId": "hrms-api",
    "userInfo": {
      "uuid": "admin-uuid-001"
    }
  }
}'
```

#### Search by Department and Designation

```bash
curl -X POST "http://localhost:8080/egov-hrms/employees/_search?tenantId=pb.amritsar&departments=ENGINEERING&designations=ENGINEER" \
  -H "Content-Type: application/json" \
  -d '{
  "RequestInfo": {
    "apiId": "hrms-api",
    "userInfo": {
      "uuid": "admin-uuid-001"
    }
  }
}'
```

#### Search Active Employees

```bash
curl -X POST "http://localhost:8080/egov-hrms/employees/_search?tenantId=pb.amritsar&isActive=true" \
  -H "Content-Type: application/json" \
  -d '{
  "RequestInfo": {
    "apiId": "hrms-api",
    "userInfo": {
      "uuid": "admin-uuid-001"
    }
  }
}'
```

### 4. Get Employee Count

```bash
curl -X POST "http://localhost:8080/egov-hrms/employees/_count?tenantId=pb.amritsar" \
  -H "Content-Type: application/json" \
  -d '{
  "RequestInfo": {
    "apiId": "hrms-api",
    "userInfo": {
      "uuid": "admin-uuid-001"
    }
  }
}'
```

### 5. Deactivate Employee

```bash
curl -X POST http://localhost:8080/egov-hrms/employees/_update \
  -H "Content-Type: application/json" \
  -d '{
  "RequestInfo": {
    "apiId": "hrms-api",
    "msgId": "deactivate-employee-001",
    "userInfo": {
      "uuid": "admin-uuid-001"
    }
  },
  "Employees": [
    {
      "uuid": "EMPLOYEE_UUID_HERE",
      "code": "EMP-PB-001",
      "tenantId": "pb.amritsar",
      "IsActive": false,
      "deactivationDetails": [
        {
          "reasonForDeactivation": "RETIRED",
          "effectiveFrom": 1672531200000,
          "orderNo": "ORDER-2024-001",
          "remarks": "Retirement after 30 years of service",
          "tenantId": "pb.amritsar"
        }
      ]
    }
  ]
}'
```

### 6. Reactivate Employee

```bash
curl -X POST http://localhost:8080/egov-hrms/employees/_update \
  -H "Content-Type: application/json" \
  -d '{
  "RequestInfo": {
    "apiId": "hrms-api",
    "msgId": "reactivate-employee-001",
    "userInfo": {
      "uuid": "admin-uuid-001"
    }
  },
  "Employees": [
    {
      "uuid": "EMPLOYEE_UUID_HERE",
      "code": "EMP-PB-001",
      "tenantId": "pb.amritsar",
      "IsActive": true,
      "reActivateEmployee": true,
      "reactivationDetails": [
        {
          "reasonForReactivation": "REJOINED",
          "effectiveFrom": 1704067200000,
          "orderNo": "ORDER-2024-002",
          "remarks": "Rejoined after contract renewal",
          "tenantId": "pb.amritsar"
        }
      ]
    }
  ]
}'
```

### 7. Health Check

```bash
curl -X GET http://localhost:8080/health
```

Expected response:
```json
{
  "status": "UP",
  "service": "egov-hrms"
}
```

## Testing with Postman

Import the Postman collection: `pkg/egov-hrms_postman_collection.json`

## Common Error Codes

| Code | Description |
|------|-------------|
| `HRMS_INVALID_REQUEST` | Invalid request body or parameters |
| `HRMS_INVALID_EMP_TYPE` | Invalid employee type (not in MDMS) |
| `HRMS_INVALID_DEPT_CODE` | Invalid department code |
| `HRMS_INVALID_DESG_CODE` | Invalid designation code |
| `HRMS_INVALID_CURRENT_ASSGN` | Invalid current assignment configuration |
| `HRMS_USER_EXIST_MOB` | Mobile number already exists |
| `HRMS_UPDATE_EMPLOYEE_CODE_CHANGE` | Cannot change employee code |
| `HRMS_INTERNAL_ERROR` | Internal server error |

## Automated Testing

Run integration tests:

```bash
make test
```

## Performance Testing

Use Apache Bench for load testing:

```bash
ab -n 1000 -c 10 -p create_employee.json -T application/json http://localhost:8080/egov-hrms/employees/_create
```
```

---

## Postman Collection

### pkg/egov-hrms_postman_collection.json

```json
{
  "info": {
    "name": "eGov HRMS API",
    "description": "Complete API collection for eGov HRMS service",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "Health Check",
      "request": {
        "method": "GET",
        "header": [],
        "url": {
          "raw": "{{base_url}}/health",
          "host": ["{{base_url}}"],
          "path": ["health"]
        }
      }
    },
    {
      "name": "Create Employee",
      "request": {
        "method": "POST",
        "header": [
          {
            "key": "Content-Type",
            "value": "application/json"
          }
        ],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"RequestInfo\": {\n    \"apiId\": \"hrms-api\",\n    \"ver\": \"1.0\",\n    \"userInfo\": {\n      \"uuid\": \"admin-uuid-001\",\n      \"userName\": \"admin\",\n      \"tenantId\": \"pb.amritsar\"\n    }\n  },\n  \"Employees\": [\n    {\n      \"tenantId\": \"pb.amritsar\",\n      \"employeeType\": \"PERMANENT\",\n      \"user\": {\n        \"name\": \"John Doe\",\n        \"mobileNumber\": \"9876543210\",\n        \"dob\": 631152000000,\n        \"roles\": [\n          {\n            \"code\": \"EMPLOYEE\",\n            \"tenantId\": \"pb.amritsar\"\n          }\n        ]\n      },\n      \"jurisdictions\": [\n        {\n          \"hierarchy\": \"ADMIN\",\n          \"boundary\": \"Zone-1\",\n          \"boundaryType\": \"Zone\",\n          \"tenantId\": \"pb.amritsar\"\n        }\n      ],\n      \"assignments\": [\n        {\n          \"designation\": \"ENGINEER\",\n          \"department\": \"ENGINEERING\",\n          \"isCurrentAssignment\": true,\n          \"tenantId\": \"pb.amritsar\"\n        }\n      ]\n    }\n  ]\n}"
        },
        "url": {
          "raw": "{{base_url}}/egov-hrms/employees/_create",
          "host": ["{{base_url}}"],
          "path": ["egov-hrms", "employees", "_create"]
        }
      }
    },
    {
      "name": "Search Employees",
      "request": {
        "method": "POST",
        "header": [
          {
            "key": "Content-Type",
            "value": "application/json"
          }
        ],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"RequestInfo\": {\n    \"apiId\": \"hrms-api\",\n    \"userInfo\": {\n      \"uuid\": \"admin-uuid-001\"\n    }\n  }\n}"
        },
        "url": {
          "raw": "{{base_url}}/egov-hrms/employees/_search?tenantId=pb.amritsar&limit=10",
          "host": ["{{base_url}}"],
          "path": ["egov-hrms", "employees", "_search"],
          "query": [
            {
              "key": "tenantId",
              "value": "pb.amritsar"
            },
            {
              "key": "limit",
              "value": "10"
            }
          ]
        }
      }
    },
    {
      "name": "Employee Count",
      "request": {
        "method": "POST",
        "header": [
          {
            "key": "Content-Type",
            "value": "application/json"
          }
        ],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"RequestInfo\": {\n    \"apiId\": \"hrms-api\",\n    \"userInfo\": {\n      \"uuid\": \"admin-uuid-001\"\n    }\n  }\n}"
        },
        "url": {
          "raw": "{{base_url}}/egov-hrms/employees/_count?tenantId=pb.amritsar",
          "host": ["{{base_url}}"],
          "path": ["egov-hrms", "employees", "_count"],
          "query": [
            {
              "key": "tenantId",
              "value": "pb.amritsar"
            }
          ]
        }
      }
    }
  ],
  "variable": [
    {
      "key": "base_url",
      "value": "http://localhost:8080"
    }
  ]
}
```

---

## Summary

This complete implementation includes:

✅ **All Go source files** (models, services, handlers, repositories)
✅ **Kafka integration** (producer & consumer)
✅ **Database migrations** (SQL scripts)
✅ **Docker deployment** (Dockerfile, docker-compose.yml)
✅ **Configuration** (YAML, environment variables)
✅ **Build automation** (Makefile)
✅ **API documentation** (Swagger, README)
✅ **Testing guide** (cURL commands, Postman collection)

### Next Steps:

1. **Initialize Go modules**: `go mod download`
2. **Run migrations**: `make migrate`
3. **Generate Swagger docs**: `make swagger`
4. **Start the service**: `make run`
5. **Test APIs**: Use curl commands or Postman collection
6. **Deploy with Docker**: `make docker-run`
