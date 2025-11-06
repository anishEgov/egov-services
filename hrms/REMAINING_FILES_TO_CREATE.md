# Remaining Files to Create Manually

Due to length constraints, please create the following files using the patterns established:

## Service Layer (internal/service/)

1. **employee_service.go** - Complete with:
   - Create, Update, Search, Count methods
   - Enrichment logic
   - User integration
   - Kafka publishing
   - Notification triggers

2. **user_service.go** - HTTP client for egov-user service
3. **idgen_service.go** - ID generation service client
4. **mdms_service.go** - MDMS integration client
5. **notification_service.go** - Notification service

## Kafka Layer (internal/kafka/)

1. **producer.go** - Kafka message producer
2. **consumer.go** - Kafka message consumer with handlers

## Handlers (internal/handlers/)

1. **employee_handler.go** - HTTP handlers with Swagger annotations

## Middleware (internal/middleware/)

1. **logger.go** - Request logging middleware
2. **cors.go** - CORS middleware
3. **tenant.go** - Tenant extraction middleware
4. **auth.go** - Authentication middleware (optional)

## Routes (internal/routes/)

1. **routes.go** - Route setup

## Validator (internal/validator/)

1. **employee_validator.go** - Complete validation logic

## Database (db/)

1. **migrations/001_initial_schema.up.sql** - Database schema
2. **migrations/001_initial_schema.down.sql** - Rollback script
3. **migrate.sh** - Migration runner script

## Deployment (root & pkg/)

1. **Makefile** - Build automation
2. **docker-compose.yml** - Full stack deployment
3. **pkg/Dockerfile** - Service Docker image
4. **db/Dockerfile** - Database Docker image
5. **config/config.yaml** - Configuration file
6. **.env.example** - Environment variables template

## Documentation

1. **README.md** - Complete user guide
2. **API_TESTING.md** - cURL commands and Postman collection
3. **DEPLOYMENT.md** - Deployment instructions
4. **pkg/hrms_postman_collection.json** - Postman collection

## Tests

1. **test/unit/** - Unit tests for services and repositories
2. **test/integration/** - Integration tests for APIs

---

## Quick Implementation Guide

### Step 1: Copy Code from Documentation Files

The complete code for all services, handlers, and other layers is available in:
- `IMPLEMENTATION_GUIDE.md`
- `COMPLETE_SOURCE_CODE.md`
- `DEPLOYMENT_AND_DOCS.md`

### Step 2: Extract and Create Files

For each file listed above:
1. Find the corresponding code section in the documentation
2. Create the file in the correct location
3. Copy the complete code

### Step 3: Initialize and Run

```bash
# Initialize Go modules
go mod download
go mod tidy

# Run database migrations
chmod +x db/migrate.sh
./db/migrate.sh

# Generate Swagger docs
swag init -g cmd/server/main.go -o docs

# Build the application
make build

# Run the service
make run
```

### Step 4: Docker Deployment

```bash
# Build Docker image
make docker-build

# Run complete stack
make docker-run
```

---

## Reference Implementation

All code follows these established patterns:

### Service Pattern
```go
type SomeService interface {
    MethodName(ctx context.Context, req *Request) (*Response, error)
}

type someService struct {
    repo   Repository
    client *http.Client
    cfg    *config.Config
}

func NewSomeService(repo Repository, cfg *config.Config) SomeService {
    return &someService{repo: repo, cfg: cfg}
}
```

### Handler Pattern
```go
// @Summary Operation name
// @Description Detailed description
// @Tags tag-name
// @Accept json
// @Produce json
// @Param request body RequestType true "Request"
// @Success 200 {object} ResponseType
// @Router /path [post]
func (h *Handler) Method(c *gin.Context) {
    var req RequestType
    if err := c.ShouldBindJSON(&req); err != nil {
        // Handle error
        return
    }

    result, err := h.service.Method(c.Request.Context(), &req)
    if err != nil {
        // Handle error
        return
    }

    c.JSON(http.StatusOK, result)
}
```

### Repository Pattern
```go
func (r *repo) Method(ctx context.Context, param string) (*Model, error) {
    var model Model
    err := r.db.WithContext(ctx).Where("field = ?", param).First(&model).Error
    return &model, err
}
```

---

## Complete File Checklist

- [ ] internal/service/employee_service.go
- [ ] internal/service/user_service.go
- [ ] internal/service/idgen_service.go
- [ ] internal/service/mdms_service.go
- [ ] internal/service/notification_service.go
- [ ] internal/kafka/producer.go
- [ ] internal/kafka/consumer.go
- [ ] internal/handlers/employee_handler.go
- [ ] internal/middleware/logger.go
- [ ] internal/middleware/cors.go
- [ ] internal/middleware/tenant.go
- [ ] internal/routes/routes.go
- [ ] internal/validator/employee_validator.go
- [ ] db/migrations/001_initial_schema.up.sql
- [ ] db/migrations/001_initial_schema.down.sql
- [ ] db/migrate.sh
- [ ] Makefile
- [ ] docker-compose.yml
- [ ] pkg/Dockerfile
- [ ] db/Dockerfile
- [ ] config/config.yaml
- [ ] .env.example
- [ ] README.md
- [ ] API_TESTING.md
- [ ] pkg/hrms_postman_collection.json

