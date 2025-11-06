# EGOV-HRMS Service - Technical Design Document

**Version:** 1.4.0
**Platform:** eGov DIGIT
**Language:** Java 17 / Spring Boot 3.2.2
**Database:** PostgreSQL
**Message Broker:** Apache Kafka

---

## 1. Service Overview

### 1.1 Purpose

The **eGov-HRMS (Human Resource Management System)** service is a comprehensive employee management platform within the DIGIT ecosystem. It provides centralized management of all government employees enrolled in the system, including their assignments, jurisdictions, service history, qualifications, and career progression.

### 1.2 Key Features

- **Employee Lifecycle Management**: Create, update, search, and deactivate/reactivate employees
- **Assignment Management**: Track employee positions, designations, departments, and reporting hierarchies
- **Jurisdiction Management**: Define geographical/administrative boundaries of employee authority
- **Service History Tracking**: Maintain historical records of employee service across locations
- **Educational Qualifications**: Record and validate employee education credentials
- **Departmental Tests**: Track government/departmental test certifications
- **Document Management**: Store references to employee-related documents
- **User Integration**: Synchronizes with egov-user service to create login credentials
- **Individual Service Integration**: Option to integrate with Individual service for health domain
- **Notification Service**: SMS and Email notifications on employee creation and reactivation
- **Employee Count Metrics**: Aggregate counts of active/inactive employees by tenant

### 1.3 Position in DIGIT Ecosystem

HRMS acts as a **master employee registry** that:
- Extends egov-user by adding employment-specific attributes
- Integrates with MDMS for master data validation (departments, designations, roles, etc.)
- Uses ID Gen service for generating unique employee codes
- Publishes employee data to Kafka for asynchronous processing
- Stores document references via egov-filestore service
- Sends notifications via notification services

### 1.4 Business Context

Every employee created in HRMS is also created as a user in the egov-user service with type `EMPLOYEE`. The employee code serves as the username for authentication. This dual-nature ensures that employees can:
1. Be authenticated and authorized in the system (via egov-user)
2. Have detailed HR attributes and organizational context (via HRMS)

---

## 2. Architecture & Module Design

### 2.1 Overall Architecture

The service follows a **layered architecture** pattern:

```
┌─────────────────────────────────────────┐
│         Controller Layer                │  ← REST endpoints, request validation
├─────────────────────────────────────────┤
│         Validator Layer                 │  ← Business rule validation
├─────────────────────────────────────────┤
│         Service Layer                   │  ← Business logic, orchestration
├─────────────────────────────────────────┤
│      Repository / Data Layer            │  ← Database queries, JDBC operations
├─────────────────────────────────────────┤
│         Producer / Consumer             │  ← Kafka integration
└─────────────────────────────────────────┘
```

**Key Architectural Patterns:**
- **Dependency Injection**: Spring Boot autowiring for loose coupling
- **Async Processing**: Kafka-based event-driven architecture for persistence
- **Multi-tenancy**: Tenant-aware data isolation via schema/tenant-id
- **Enrichment Pattern**: Controller accepts minimal input, service enriches before persistence
- **Validation Segregation**: Separate validator classes for create/update/search operations

### 2.2 Package Structure

```
org.egov.hrms/
├── config/                    # Configuration classes
│   └── PropertiesManager      # Centralized configuration properties
├── consumer/                  # Kafka consumers
│   └── HrmsConsumer          # Listens to update and email notification topics
├── model/                     # Domain models (POJOs)
│   ├── Employee              # Core employee entity
│   ├── Assignment            # Position assignments
│   ├── Jurisdiction          # Geographical authority
│   ├── ServiceHistory        # Service record
│   ├── EducationalQualification
│   ├── DepartmentalTest
│   ├── DeactivationDetails
│   ├── ReactivationDetails
│   ├── EmployeeDocument
│   ├── Role
│   ├── AuditDetails
│   └── enums/                # Enumerations (UserType, Gender, etc.)
├── producer/                  # Kafka producers
│   └── HRMSProducer          # Publishes to Kafka topics
├── repository/               # Data access layer
│   ├── EmployeeRepository    # Employee CRUD operations
│   ├── EmployeeQueryBuilder  # Dynamic query construction
│   ├── EmployeeRowMapper     # ResultSet to object mapping
│   ├── EmployeeCountRowMapper
│   └── RestCallRepository    # External service calls
├── service/                  # Business logic
│   ├── EmployeeService       # Core employee operations
│   ├── UserService           # Integration with egov-user
│   ├── DefaultUserService    # Default user service implementation
│   ├── IndividualService     # Integration with Individual service
│   ├── IdGenService          # ID generation
│   ├── MDMSService           # Master data integration
│   └── NotificationService   # SMS/Email notifications
├── utils/                    # Utility classes
│   ├── HRMSConstants         # Application constants
│   ├── ErrorConstants        # Error codes and messages
│   ├── HRMSUtils             # Helper methods
│   ├── ResponseInfoFactory   # Response construction
│   └── NotificationUtil      # Notification helpers
├── web/                      # Web layer
│   ├── contract/             # Request/Response DTOs
│   │   ├── EmployeeRequest
│   │   ├── EmployeeResponse
│   │   ├── EmployeeSearchCriteria
│   │   ├── User
│   │   ├── UserRequest
│   │   └── UserResponse
│   ├── controller/           # REST controllers
│   │   └── EmployeeController
│   └── validator/            # Validation logic
│       └── EmployeeValidator
└── resources/
    ├── application.properties # Configuration
    └── db/migration/         # Flyway database migrations
```

### 2.3 Module Responsibilities

| Module | Responsibility |
|--------|---------------|
| **Controller** | HTTP request handling, parameter binding, response serialization |
| **Validator** | Request validation, MDMS data validation, business rule enforcement |
| **Service** | Business logic orchestration, enrichment, external service integration |
| **Repository** | Database operations, query construction, transaction management |
| **Producer** | Publishing events to Kafka topics |
| **Consumer** | Consuming events from Kafka, triggering downstream processing |
| **Config** | Centralized configuration management |
| **Utils** | Shared utilities, constants, helper functions |

### 2.4 Kafka Consumers & Producers

**Kafka Producers:**
- Publishes to tenant-specific topics using `MultiStateInstanceUtil`
- Topics:
  - `save-hrms-employee`: Employee creation persistence
  - `update-hrms-employee`: Employee update persistence
  - `egov.core.notification.sms`: SMS notifications
  - `egov-hrms-update`: Update data propagation
  - `hrms-send-email-notification`: Email notifications

**Kafka Consumers:**
- Listens to:
  - `egov-hrms-update`: Triggers update persistence and reactivation notifications
  - `hrms-send-email-notification`: Processes email notifications

**Event Flow:**
1. Controller accepts request → validates → enriches
2. Service publishes to Kafka topic
3. Consumer processes event asynchronously
4. Repository persists to database

---

## 3. API Contract

**Base Path:** `/egov-hrms/employees`

### 3.1 Create Employee

**Endpoint:** `POST /employees/_create`

**Purpose:** Creates one or more employees in the system. Supports bulk creation.

**Request Headers:**
- `Content-Type: application/json`
- Authentication headers (as per DIGIT standards)

**Request Body:**
```json
{
  "RequestInfo": { ... },
  "Employees": [
    {
      "code": "EMP-<city>-<seq>",  // Optional, auto-generated if not provided
      "employeeStatus": "EMPLOYED",
      "employeeType": "PERMANENT",
      "dateOfAppointment": 1234567890000,
      "tenantId": "pb.amritsar",
      "jurisdictions": [
        {
          "hierarchy": "ADMIN",
          "boundary": "Zone1",
          "boundaryType": "Zone"
        }
      ],
      "assignments": [
        {
          "designation": "ENGINEER",
          "department": "ENG",
          "fromDate": 1234567890000,
          "toDate": null,
          "isCurrentAssignment": true,
          "isHOD": false,
          "reportingTo": "EMP-PB-001"
        }
      ],
      "serviceHistory": [...],
      "education": [...],
      "tests": [...],
      "documents": [...],
      "user": {
        "name": "John Doe",
        "mobileNumber": "9876543210",
        "emailId": "john@example.com",
        "gender": "MALE",
        "dob": 631152000000,
        "roles": [
          {
            "code": "EMPLOYEE",
            "tenantId": "pb.amritsar"
          }
        ],
        "type": "EMPLOYEE",
        "active": true
      }
    }
  ]
}
```

**Key Fields & Validations:**

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| `code` | String(256) | No | Unique per tenant, auto-generated if empty |
| `employeeType` | String(250) | Yes | Must exist in MDMS EmployeeType |
| `employeeStatus` | String(250) | No | Must exist in MDMS EmployeeStatus |
| `tenantId` | String(250) | Yes | Valid tenant |
| `dateOfAppointment` | Long | No | Cannot be in future, must be after DOB |
| `jurisdictions` | Array | Yes | Min 1, Max 50. At least one active jurisdiction required |
| `assignments` | Array | No | Max 50. Exactly one current assignment required |
| `serviceHistory` | Array | No | Max 25 |
| `education` | Array | No | Max 25 |
| `tests` | Array | No | Max 25 |
| `documents` | Array | No | Max 50 |
| `user.name` | String(250) | Yes | Employee full name |
| `user.mobileNumber` | String | Yes | 9-10 digits, unique across system |
| `user.dob` | Long | Yes | Cannot be in future or after appointment date |
| `user.roles` | Array | Yes | Roles must exist in MDMS |

**Assignment Constraints:**
- Exactly one `isCurrentAssignment: true` must be present
- Assignment periods cannot overlap
- Current assignment must not have `toDate`
- Non-current assignments must have `toDate`
- `fromDate <= toDate`

**Response (202 Accepted):**
```json
{
  "ResponseInfo": { ... },
  "Employees": [
    {
      "id": 123456789,
      "uuid": "uuid-generated",
      "code": "EMP-PB-001",
      "isActive": true,
      // ... all other fields with generated IDs and audit details
    }
  ]
}
```

---

### 3.2 Update Employee

**Endpoint:** `POST /employees/_update`

**Purpose:** Updates existing employee details. Supports bulk update. Can be used for deactivation and reactivation.

**Request Body:** Similar to create, with mandatory fields:
- `id` (employee DB ID)
- `uuid` (employee UUID)
- `code` (employee code - cannot be changed)

**Update Rules:**
1. Employee code **cannot be changed**
2. Once created, child records (assignments, jurisdictions, etc.) **cannot be deleted**, only modified or new ones added
3. Mobile number can be changed but must be unique
4. Deactivation requires `deactivationDetails` to be provided
5. Reactivation requires `reactivationDetails` and setting `reActivateEmployee: true`

**Deactivation Flow:**
```json
{
  "Employees": [
    {
      "uuid": "existing-uuid",
      "isActive": false,
      "deactivationDetails": [
        {
          "reasonForDeactivation": "RETIRED",
          "effectiveFrom": 1234567890000,
          "orderNo": "ORDER-123",
          "remarks": "Retirement"
        }
      ]
    }
  ]
}
```

**Reactivation Flow:**
```json
{
  "Employees": [
    {
      "uuid": "existing-uuid",
      "isActive": true,
      "reActivateEmployee": true,
      "reactivationDetails": [
        {
          "reasonForReactivation": "REJOINED",
          "effectiveFrom": 1234567890000,
          "orderNo": "ORDER-456"
        }
      ]
    }
  ]
}
```

**Response (202 Accepted):** Same as create

---

### 3.3 Search Employee

**Endpoint:** `POST /employees/_search`

**Purpose:** Search employees based on various criteria. Supports pagination.

**Query Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tenantId` | String | Yes (for most searches) | Tenant identifier |
| `offset` | Integer | No | Pagination offset (default: 0) |
| `limit` | Integer | No | Results per page (default: 200) |

**Request Body:**
```json
{
  "RequestInfo": { ... }
}
```

**Model Attributes (via @ModelAttribute):**

| Field | Type | Description |
|-------|------|-------------|
| `codes` | List\<String\> | Employee codes |
| `names` | List\<String\> | Employee names (searches in user service) |
| `departments` | List\<String\> | Department codes |
| `designations` | List\<String\> | Designation codes |
| `roles` | List\<String\> | Role codes (searches in user service) |
| `ids` | List\<Long\> | Employee IDs |
| `employeestatuses` | List\<String\> | Employment statuses |
| `employeetypes` | List\<String\> | Employment types |
| `uuids` | List\<String\> | Employee UUIDs |
| `userServiceUuids` | List\<String\> | User service UUIDs |
| `positions` | List\<Long\> | Position IDs |
| `phone` | String | Phone number (searches in user service) |
| `isActive` | Boolean | Active status filter |
| `asOnDate` | Long | Date for assignment filtering (requires departments & designations) |
| `includeUnassigned` | Boolean | Include employees without assignments |

**Search Authorization:**
- **Open Search**: Only users with roles in `open.search.enabled.roles` (default: SUPERUSER) can search without criteria
- **Citizens**: Cannot search by IDs
- **Phone/Name/Roles**: Requires tenantId

**Response (200 OK):**
```json
{
  "ResponseInfo": { ... },
  "Employees": [ ... ],
  "TotalCount": 150
}
```

---

### 3.4 Count Employees

**Endpoint:** `POST /employees/_count`

**Purpose:** Get count of active and inactive employees in a tenant.

**Query Parameters:**
- `tenantId` (required): Tenant identifier

**Request Body:**
```json
{
  "RequestInfo": { ... }
}
```

**Response (200 OK):**
```json
{
  "ResponseInfo": { ... },
  "EmployeCount": {
    "totalEmployee": "250",
    "activeEmployee": "200",
    "inactiveEmployee": "50"
  }
}
```

---

## 4. Data Model / Persistence

### 4.1 Database Schema

**Database:** PostgreSQL
**Schema Pattern:** Multi-tenant with tenant-aware schema resolution

#### 4.1.1 Core Tables

**1. eg_hrms_employee** (Main employee table)

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGINT | NOT NULL | Auto-generated ID |
| uuid | VARCHAR(1024) | PRIMARY KEY | Unique identifier |
| code | VARCHAR(250) | UNIQUE (code, tenantid) | Employee code (username) |
| dateOfAppointment | BIGINT | | Appointment date (epoch ms) |
| employeestatus | VARCHAR(250) | | Employment status |
| employeetype | VARCHAR(250) | | Type of employment |
| active | BOOLEAN | | Active status |
| reactivateemployee | BOOLEAN | | Reactivation flag |
| tenantid | VARCHAR(250) | NOT NULL | Tenant identifier |
| createdby | VARCHAR(250) | NOT NULL | Creator UUID |
| createddate | BIGINT | NOT NULL | Creation timestamp |
| lastmodifiedby | VARCHAR(250) | | Last modifier UUID |
| lastModifiedDate | BIGINT | | Last modification timestamp |

**Indexes:**
- PRIMARY KEY: `uuid`
- UNIQUE: `(code, tenantid)`
- INDEX: `code`, `tenantid`

---

**2. eg_hrms_assignment**

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| uuid | VARCHAR(1024) | PRIMARY KEY | Assignment ID |
| employeeid | VARCHAR(1024) | FOREIGN KEY → employee(uuid), NOT NULL | Employee reference |
| position | BIGINT | | Position sequence number |
| department | VARCHAR(250) | | Department code |
| designation | VARCHAR(250) | | Designation code |
| fromdate | BIGINT | | Assignment start (epoch ms) |
| todate | BIGINT | | Assignment end (epoch ms) |
| govtordernumber | VARCHAR(250) | | Government order number |
| reportingto | VARCHAR(250) | | Reporting manager code |
| isHOD | BOOLEAN | | Head of department flag |
| iscurrentassignment | BOOLEAN | | Current assignment flag |
| tenantid | VARCHAR(250) | NOT NULL | Tenant identifier |
| createdby | VARCHAR(250) | NOT NULL | Audit field |
| createddate | BIGINT | NOT NULL | Audit field |
| lastmodifiedby | VARCHAR(250) | | Audit field |
| lastModifiedDate | BIGINT | | Audit field |
| isActive | BOOLEAN | | Soft delete flag |

**Constraints:**
- CHECK: `fromdate <= todate`
- ON DELETE CASCADE

**Indexes:** `department`, `position`, `designation`

---

**3. eg_hrms_jurisdiction**

| Column | Type | Constraints |
|--------|------|-------------|
| uuid | VARCHAR(1024) | PRIMARY KEY |
| employeeid | VARCHAR(1024) | FK → employee, NOT NULL |
| hierarchy | VARCHAR(250) | NOT NULL |
| boundarytype | VARCHAR(250) | NOT NULL |
| boundary | VARCHAR(250) | NOT NULL |
| tenantid | VARCHAR(250) | NOT NULL |
| isActive | BOOLEAN | |
| + Audit columns | | |

**Constraints:** ON DELETE CASCADE

---

**4. eg_hrms_servicehistory**

| Column | Type | Constraints |
|--------|------|-------------|
| uuid | VARCHAR(1024) | PRIMARY KEY |
| employeeid | VARCHAR(1024) | FK → employee, NOT NULL |
| servicestatus | VARCHAR(250) | |
| servicefrom | BIGINT | |
| serviceto | BIGINT | |
| ordernumber | VARCHAR(250) | |
| isCurrentPosition | BOOLEAN | |
| location | VARCHAR(250) | |
| tenantid | VARCHAR(250) | NOT NULL |
| + Audit columns | | |

**Constraints:** ON DELETE CASCADE

---

**5. eg_hrms_educationaldetails**

| Column | Type | Constraints |
|--------|------|-------------|
| uuid | VARCHAR(1024) | PRIMARY KEY |
| employeeid | VARCHAR(1024) | FK → employee, NOT NULL |
| qualification | VARCHAR(250) | |
| stream | VARCHAR(250) | |
| yearofpassing | BIGINT | |
| university | VARCHAR(250) | |
| remarks | VARCHAR(250) | |
| isActive | BOOLEAN | |
| tenantid | VARCHAR(250) | NOT NULL |
| + Audit columns | | |

**Constraints:** ON DELETE CASCADE

---

**6. eg_hrms_departmentaltests**

| Column | Type | Constraints |
|--------|------|-------------|
| uuid | VARCHAR(1024) | PRIMARY KEY |
| employeeid | VARCHAR(1024) | FK → employee, NOT NULL |
| test | VARCHAR(250) | |
| yearofpassing | BIGINT | |
| remarks | VARCHAR(250) | |
| isActive | BOOLEAN | |
| tenantid | VARCHAR(250) | NOT NULL |
| + Audit columns | | |

**Constraints:** ON DELETE CASCADE

---

**7. eg_hrms_empdocuments**

| Column | Type | Constraints |
|--------|------|-------------|
| uuid | VARCHAR(1024) | PRIMARY KEY |
| employeeid | VARCHAR(1024) | FK → employee, NOT NULL |
| documentid | VARCHAR(250) | NOT NULL |
| documentname | VARCHAR(250) | |
| referencetype | VARCHAR(250) | |
| referenceid | VARCHAR(250) | NOT NULL |
| tenantid | VARCHAR(250) | NOT NULL |
| + Audit columns | | |

**Constraints:** ON DELETE CASCADE

---

**8. eg_hrms_deactivationdetails**

| Column | Type | Constraints |
|--------|------|-------------|
| uuid | VARCHAR(1024) | PRIMARY KEY |
| employeeid | VARCHAR(1024) | FK → employee, NOT NULL |
| reasonfordeactivation | VARCHAR(250) | |
| effectivefrom | BIGINT | |
| ordernumber | VARCHAR(250) | |
| remarks | VARCHAR(250) | |
| tenantid | VARCHAR(250) | NOT NULL |
| + Audit columns | | |

**Constraints:** ON DELETE CASCADE

---

**9. eg_hrms_reactivationdetails**

| Column | Type | Constraints |
|--------|------|-------------|
| uuid | VARCHAR(1024) | PRIMARY KEY |
| employeeid | VARCHAR(1024) | FK → employee, NOT NULL |
| reasonforreactivation | VARCHAR(250) | |
| effectivefrom | BIGINT | |
| ordernumber | VARCHAR(250) | |
| remarks | VARCHAR(250) | |
| tenantid | VARCHAR(250) | NOT NULL |
| + Audit columns | | |

**Constraints:** ON DELETE CASCADE
**Indexes:** `employeeid`

---

**10. Database Sequences**

- `EG_HRMS_POSITION`: Generates unique position IDs for assignments

---

### 4.2 Tenant-Aware Data Access

The repository layer uses `MultiStateInstanceUtil` to:
1. Replace schema placeholders in queries with tenant-specific schemas
2. Support central instance multi-tenancy (configured via `is.environment.central.instance`)
3. Parse tenant hierarchy to determine state-level schema

**Query Pattern:**
```java
String query = "SELECT * FROM %s.eg_hrms_employee WHERE tenantid = ?";
query = multiStateInstanceUtil.replaceSchemaPlaceholder(query, tenantId);
// Result: "SELECT * FROM pb.eg_hrms_employee WHERE tenantid = ?"
```

### 4.3 Audit Trail

All tables include:
- `createdby`: UUID of user who created the record
- `createddate`: Epoch milliseconds of creation
- `lastmodifiedby`: UUID of user who last modified
- `lastModifiedDate`: Epoch milliseconds of last modification

Audit details are enriched from `RequestInfo.userInfo` during create/update operations.

### 4.4 Soft Deletion

- Employee table uses `active` boolean for soft deletion
- Child tables use `isActive` boolean
- Deactivation is performed via update operation with `isActive: false` and mandatory `deactivationDetails`

---

## 5. Business Logic

### 5.1 Employee Creation Flow

**Step-by-step process in `EmployeeService.create()`:**

1. **ID Generation** (`IdGenService.setIds()`)
   - Calls egov-idgen service to generate employee codes
   - Format: `EMP-[city]-[SEQ_EG_HRMS_EMP_CODE]`
   - Sets UUIDs for all nested entities (assignments, jurisdictions, etc.)

2. **Enrichment** (`enrichCreateRequest()`)
   - Sets audit details (createdBy, createdDate)
   - Generates UUIDs for all child objects
   - Sets default values (isActive: true, isCurrentPosition: false, etc.)
   - Fetches next position ID from sequence for assignments

3. **User Creation** (`createUser()`)
   - Determines which user service to use (egov-user or Individual service)
   - Enriches user object:
     - Sets `userName` = employee code
     - Generates password (if auto-generation enabled)
     - Sets `type` = "EMPLOYEE"
     - Sets `active` = true
   - Calls external user service
   - Updates employee with returned user UUID and ID

4. **Email Notification Publishing**
   - Publishes to `hrms-send-email-notification` topic
   - Contains employee details with plain-text password

5. **Kafka Event Publishing**
   - Sets password to null after email notification
   - Publishes to tenant-specific `save-hrms-employee` topic
   - Event will be consumed asynchronously for DB persistence

6. **SMS Notification**
   - Sends SMS to employee mobile number with credentials
   - Contains app link and temporary password

7. **Response Generation**
   - Returns `EmployeeResponse` with enriched employee objects
   - HTTP Status: 202 Accepted (async processing)

### 5.2 Employee Update Flow

**Step-by-step process in `EmployeeService.update()`:**

1. **Existing Employee Fetch**
   - Searches for existing employees by UUIDs
   - Validates that employees exist

2. **Update Enrichment** (`enrichUpdateRequest()`)
   - Validates employee code hasn't changed
   - Sets lastModifiedBy and lastModifiedDate
   - Generates IDs for new child records
   - Updates audit details for modified child records
   - Links documents to deactivation/reactivation IDs

3. **User Update** (`updateUser()`)
   - Updates user in egov-user service
   - Sets `active` = false if employee is deactivated
   - Sets `active` = true if employee is reactivated

4. **Kafka Event Publishing**
   - Publishes to `egov-hrms-update` topic
   - Consumer will re-publish to `update-hrms-employee` for persistence

5. **Response Generation**
   - Returns updated employee data
   - HTTP Status: 202 Accepted

### 5.3 Employee Search Flow

**Complex search logic in `EmployeeService.search()`:**

1. **User Service Pre-filtering**
   - If search includes `phone`, `roles`, `codes`, or `names`:
     - Calls egov-user service to get user UUIDs
     - Filters employee criteria to only these UUIDs
     - Returns empty if no users match

2. **Assignment-based Filtering**
   - If `departments`, `designations`, `positions`, or `asOnDate` is provided:
     - Queries assignment table for matching employee UUIDs
     - Filters employee criteria to these UUIDs

3. **Unassigned Employee Filtering**
   - If `includeUnassigned: true`:
     - Finds employees with no assignments via LEFT JOIN

4. **Employee Query Execution**
   - Builds dynamic SQL with query builder
   - Executes with pagination
   - Row mapper aggregates child collections

5. **User Data Enrichment**
   - Fetches user details for all returned employees
   - Maps users to employees by UUID
   - Returns combined employee + user data

**Pagination:**
- Uses `DENSE_RANK()` window function over employee UUID
- Prevents duplicate rows due to LEFT JOINs
- Offset/limit applied on ranked results

### 5.4 Validation Rules

**Critical validations in `EmployeeValidator`:**

**Create:**
- Employee code unique per tenant
- Mobile number unique across system (auto-generates if empty)
- At least one jurisdiction, exactly one current assignment
- Assignment periods cannot overlap
- Current assignment must not have end date
- MDMS codes valid (departments, designations, roles, qualifications, etc.)
- Date validations (DOB < appointment date < assignment dates)
- Boundary validation via Boundary Service

**Update:**
- Employee must exist
- Code cannot be changed
- Child records cannot be deleted (only modified/added)
- Deactivation requires deactivationDetails
- Reactivation requires reactivationDetails and effectiveFrom validation
- All create validations apply to new child records

**Search:**
- Open search only for authorized roles
- Citizens cannot search by IDs
- Phone/name/role searches require tenantId
- asOnDate requires departments and designations

### 5.5 Password Generation

**Logic in `HRMSUtils.generatePassword()`:**

Parameters used for entropy:
1. Employee code
2. Mobile number
3. Tenant ID
4. Employee name (uppercase)

Generated password:
- Length: Configured (default 8)
- Allowed special characters: `@#$%`
- Contains mix of alphanumeric and special characters

### 5.6 Deactivation/Reactivation Logic

**Deactivation:**
- Sets `employee.isActive = false`
- Sets `user.active = false`
- Requires `deactivationDetails` with:
  - Reason (must be in MDMS)
  - Effective date (must be today, not past or future)
  - Order number

**Reactivation:**
- Sets `employee.isActive = true`
- Sets `employee.reActivateEmployee = true`
- Sets `user.active = true`
- Requires `reactivationDetails` with:
  - Reason
  - Effective date (must be >= deactivation date and <= today)
  - Order number
- Triggers reactivation notification

---

## 6. Integration & Dependencies

### 6.1 External Service Dependencies

| Service | Purpose | Endpoints Used |
|---------|---------|----------------|
| **egov-user** | User authentication & authorization | `POST /user/users/_createnovalidate`<br>`POST /user/users/_updatenovalidate`<br>`POST /user/v1/_search` |
| **egov-mdms** | Master data validation | `POST /egov-mdms-service/v1/_search` |
| **egov-idgen** | Employee code generation | `POST /egov-idgen/id/_generate` |
| **egov-localization** | Localized messages | `POST /localization/messages/v1/_search` |
| **egov-filestore** | Document storage | `POST /filestore/v1/files/url` |
| **boundary-service** | Boundary validation | `GET /boundary-service/boundary/_search` |
| **Individual** (Optional) | Health domain user management | `POST /individual/v1/_create`<br>`POST /individual/v1/_update`<br>`POST /individual/v1/_search` |

### 6.2 MDMS Master Data

**Module:** `egov-hrms`
**Masters Required:**

| Master | Description | Used In Validation |
|--------|-------------|-------------------|
| `Department` | Organizational departments | Assignment.department |
| `Designation` | Job designations | Assignment.designation |
| `EmployeeType` | Employment categories (Permanent, Contractual, etc.) | Employee.employeeType |
| `EmployeeStatus` | Employment status (Employed, On Leave, etc.) | Employee.employeeStatus, ServiceHistory.serviceStatus |
| `Qualification` | Educational qualifications | EducationalQualification.qualification |
| `EducationalStream` | Academic streams | EducationalQualification.stream |
| `DepartmentalTest` | Govt. test names | DepartmentalTest.test |
| `DeactivationReason` | Reasons for deactivation | DeactivationDetails.reasonForDeactivation |

**Module:** `ACCESSCONTROL-ROLES`
**Masters Required:**
- `roles`: Role definitions for user assignment

**Module:** `tenant`
**Masters Required:**
- `tenants`: Valid tenant configurations

### 6.3 Kafka Topics

**Published Topics:**

| Topic | Purpose | Producer | Consumer |
|-------|---------|----------|----------|
| `save-hrms-employee` | Employee creation persistence | HRMSProducer | Persister service |
| `update-hrms-employee` | Employee update persistence | HRMSProducer | Persister service |
| `egov.core.notification.sms` | SMS notifications | NotificationService | Notification service |
| `egov.core.notification.email` | Email notifications | NotificationService | Notification service |
| `egov-hrms-update` | Update data routing | HRMSProducer | HrmsConsumer |
| `hrms-send-email-notification` | Email with credentials | HRMSProducer | HrmsConsumer |

**Consumed Topics:**

| Topic | Purpose | Handler |
|-------|---------|---------|
| `egov-hrms-update` | Re-route to update-hrms-employee | HrmsConsumer.listenUpdateEmployeeData() |
| `hrms-send-email-notification` | Process email notifications | HrmsConsumer.listenUpdateEmployeeData() |

### 6.4 Service Integration Strategy

**User Service Selection:**
Controlled by qualifier configuration:
```properties
egov.hrms.user.service.qualifier=individualService
# OR
egov.hrms.user.service.qualifier=defaultUserService
```

**DefaultUserService** (egov-user integration):
- Creates users via `/user/users/_createnovalidate`
- Standard DIGIT user management
- Used for generic eGov deployments

**IndividualService** (Individual service integration):
- Creates users with locality-based registration
- Health domain specific
- Extracts locality from first jurisdiction boundary
- Used for health program implementations

---

## 7. Configuration & Environment

### 7.1 Environment Variables

#### Database Configuration
```properties
spring.datasource.url=jdbc:postgresql://localhost:5432/egov_hrms
spring.datasource.username=postgres
spring.datasource.password=postgres
spring.datasource.driver-class-name=org.postgresql.Driver
```

#### Flyway Migration
```properties
spring.flyway.url=jdbc:postgresql://localhost:5432/egov_hrms
spring.flyway.user=postgres
spring.flyway.password=postgres
spring.flyway.baseline-on-migrate=true
spring.flyway.outOfOrder=true
spring.flyway.locations=classpath:/db/migration/main,db/migration/seed
spring.flyway.enabled=true
```

#### Server Configuration
```properties
server.port=9999
server.servlet.context-path=/egov-hrms
app.timezone=UTC
```

#### Kafka Configuration
```properties
spring.kafka.bootstrap.servers=localhost:9092
spring.kafka.consumer.group-id=employee-group1
spring.kafka.consumer.key-deserializer=org.apache.kafka.common.serialization.StringDeserializer
spring.kafka.consumer.value-deserializer=org.egov.tracer.kafka.deserializer.HashMapDeserializer
spring.kafka.producer.key-serializer=org.apache.kafka.common.serialization.StringSerializer
spring.kafka.producer.value-serializer=org.springframework.kafka.support.serializer.JsonSerializer
spring.kafka.consumer.properties.spring.json.use.type.headers=false
spring.kafka.listener.missing-topics-fatal=false
```

#### Kafka Topics
```properties
kafka.topics.save.service=save-hrms-employee
kafka.topics.update.service=update-hrms-employee
kafka.topics.notification.sms=egov.core.notification.sms
kafka.topics.notification.email=egov.core.notification.email
kafka.topics.hrms.updateData=egov-hrms-update
kafka.topics.hrms.email.notification=hrms-send-email-notification
```

#### External Service URLs
```properties
# MDMS
egov.mdms.host=https://dev.digit.org
egov.mdms.search.endpoint=/egov-mdms-service/v1/_search

# User Service
egov.user.host=https://dev.digit.org
egov.user.search.endpoint=/user/v1/_search
egov.user.create.endpoint=/user/users/_createnovalidate
egov.user.update.endpoint=/user/users/_updatenovalidate

# Individual Service
egov.individual.host=https://health-dev.digit.org
egov.individual.create.endpoint=/individual/v1/_create
egov.individual.update.endpoint=/individual/v1/_update
egov.individual.search.endpoint=/individual/v1/_search
egov.individual.delete.endpoint=/individual/v1/_delete

# ID Gen
egov.idgen.host=https://dev.digit.org/
egov.idgen.path=egov-idgen/id/_generate
egov.idgen.ack.name=hrms.employeecode
egov.idgen.ack.format=EMP-[city]-[SEQ_EG_HRMS_EMP_CODE]

# Localization
egov.localization.host=https://dev.digit.org
egov.localization.search.endpoint=/localization/messages/v1/_search

# Filestore
egov.filestore.host=https://dev.digit.org
egov.filestore.url.endpoint=/filestore/v1/files/url

# Boundary Service
egov.boundary.host=http://localhost:8081
egov.boundary.search.url=/boundary-service/boundary/_search
egov.boundary.hierarchy=HCM-Moz-Hierarchy
```

#### HRMS-Specific Configuration
```properties
# User service qualifier: "individualService" or "defaultUserService"
egov.hrms.user.service.qualifier=individualService

# Pagination
egov.hrms.default.pagination.limit=200

# Password
egov.hrms.default.pwd.length=8
egov.hrms.auto.generate.password=true
egov.pwd.allowed.special.characters=@#$%

# Security
open.search.enabled.roles=SUPERUSER
decryption.abac.enable=false

# Multi-tenancy
parent.level.tenant.id=pb
state.level.tenant.id=default
is.environment.central.instance=false
state.level.tenantid.length=1
state.schema.index.position.tenantid=0

# Notifications
egov.hrms.employee.app.link=https://mseva.lgpunjab.gov.in/employee/user/login
notification.email.enabled=true
hrms.email.notification.implementation.partner=NMCP Mozambique
hrms.email.notification.website.link=https://unified-qa.digit.org/microplan-ui
```

### 7.2 Runtime Configuration Impact

| Configuration | Impact |
|---------------|--------|
| `egov.hrms.user.service.qualifier` | Determines whether to use egov-user or Individual service |
| `egov.hrms.auto.generate.password` | If true, auto-generates password; if false, password must be provided in request |
| `open.search.enabled.roles` | Comma-separated role codes that can perform open search (search without criteria) |
| `egov.hrms.default.pagination.limit` | Maximum results returned per search request |
| `is.environment.central.instance` | Enables central instance multi-tenancy with schema-based data isolation |
| `notification.email.enabled` | Enables/disables email notifications |

---

## 8. Error Handling & Logging

### 8.1 Error Response Structure

**Standard DIGIT Error Response:**
```json
{
  "ResponseInfo": {
    "apiId": "Rainmaker",
    "ver": ".01",
    "ts": null,
    "resMsgId": "uief87324",
    "msgId": "20170310130900|en_IN",
    "status": "400"
  },
  "Errors": [
    {
      "code": "HRMS_INVALID_EMPLOYEE_TYPE",
      "message": "Employee type is invalid",
      "description": "Employee type provided in the request doesn't exist in MDMS",
      "params": null
    }
  ]
}
```

### 8.2 Error Handling Mechanism

**CustomException Pattern:**
```java
// Building error map
Map<String, String> errorMap = new HashMap<>();
errorMap.put(ErrorConstants.HRMS_INVALID_DEPT_CODE, ErrorConstants.HRMS_INVALID_DEPT_MSG);

// Throwing exception
throw new CustomException(errorMap);
```

**Exception Handling Flow:**
1. Validators accumulate errors in `Map<String, String>`
2. If errors exist, throw `CustomException` with error map
3. Spring's `@ControllerAdvice` (from tracer library) catches exception
4. Converts to standard DIGIT error response
5. Returns with appropriate HTTP status code (400, 500, etc.)

### 8.3 Common Error Codes

| Error Code | Message | Cause |
|------------|---------|-------|
| `HRMS_INVALID_EMP_TYPE` | Employee type is invalid | employeeType not in MDMS |
| `HRMS_INVALID_DEPT_CODE` | Department code is invalid | department not in MDMS |
| `HRMS_INVALID_DESG_CODE` | Designation code is invalid | designation not in MDMS |
| `HRMS_INVALID_ROLE_CODE` | Role code is invalid | role not in MDMS |
| `HRMS_INVALID_CURRENT_ASSGN` | More than one current assignment | Multiple assignments with isCurrentAssignment: true |
| `HRMS_OVERLAPPING_ASSGN` | Assignment periods are overlapping | Assignment date ranges overlap |
| `HRMS_INVALID_MOB_NO` | Mobile number is invalid | Mobile number not 9-10 digits |
| `HRMS_USER_EXIST_MOB` | Mobile number already exists | Duplicate mobile number |
| `HRMS_USER_EXIST_USERNAME` | Username already exists | Duplicate employee code |
| `HRMS_UPDATE_EMPLOYEE_CODE_CHANGE` | Employee code cannot be changed | Attempt to change code in update |
| `HRMS_UPDATE_NULL_UUID` | UUID cannot be null | Missing UUID in update request |
| `HRMS_UPDATE_EMPLOYEE_NOT_EXIST` | Employee does not exist | Invalid UUID in update |
| `HRMS_INVALID_SEARCH_REQ` | User not authorized for open search | Open search by unauthorized user |
| `HRMS_USER_CREATION_FAILED` | User creation failed | Error from egov-user service |
| `TENANT_ID_EXCEPTION` | Invalid tenant ID | Tenant not configured for multi-tenancy |

### 8.4 Logging Strategy

**Log Levels:**
- **INFO**: Request entry points, Kafka publishing, external service calls
- **DEBUG**: Query execution (via `log4j.logger.org.springframework.jdbc.core = TRACE`)
- **ERROR**: Exception handling, service failures

**Key Logging Points:**
```java
// Service entry
log.info("Employee create request received for tenant: {}", tenantId);

// Kafka publishing
log.info("The Kafka topic for the tenantId : {} is : {}", tenantId, updatedTopic);

// User service call
log.info("uuid is available {}", userSearchCriteria);
log.info("searching in user service");

// Error scenarios
log.error("Exception while creating user: ", e);
log.error("request: " + request);
log.error("Exception while making the db call: ", e);
log.error("query; " + query);
```

**Correlation ID:**
- Uses `CORRELATION_ID` from Spring MDC
- Pattern: `%clr(%X{CORRELATION_ID:-})`
- Enables request tracing across microservices

---

## 9. Security

### 9.1 Authentication

**Mechanism:** JWT-based authentication via DIGIT's auth framework

**Flow:**
1. Client obtains JWT token from egov-user service
2. Token passed in request headers
3. Pre-authentication filters validate token
4. UserInfo extracted and populated in RequestInfo

**User Info Structure:**
```json
{
  "userInfo": {
    "id": 123,
    "uuid": "user-uuid",
    "userName": "EMP-PB-001",
    "name": "John Doe",
    "type": "EMPLOYEE",
    "mobileNumber": "9876543210",
    "roles": [
      {
        "code": "EMPLOYEE",
        "name": "Employee",
        "tenantId": "pb.amritsar"
      }
    ],
    "tenantId": "pb.amritsar"
  }
}
```

### 9.2 Authorization

**Role-Based Access Control (RBAC):**

| Operation | Required Permission | Notes |
|-----------|-------------------|-------|
| `/_create` | Employee creation permission | Role must allow employee creation |
| `/_update` | Employee update permission | Role must allow employee update |
| `/_search` | Open search roles (if criteria-less) | Configured in `open.search.enabled.roles` |
| `/_count` | Employee count permission | Usually admin/HRMS roles |

**Open Search Authorization:**
```java
// Only SUPERUSER (or configured roles) can search without criteria
String[] roles = propertiesManager.getOpenSearchEnabledRoles().split(",");
List<String> userRoles = requestInfo.getUserInfo().getRoles()
    .stream().map(Role::getCode).collect(Collectors.toList());

if (!userRoles.containsAny(roles)) {
    throw new CustomException("HRMS_INVALID_SEARCH_REQ", "Not authorized for open search");
}
```

**Citizen Restrictions:**
```java
// Citizens cannot search by employee IDs
if (requestInfo.getUserInfo().getType().equalsIgnoreCase("CITIZEN")
    && !CollectionUtils.isEmpty(criteria.getIds())) {
    throw new CustomException("HRMS_INVALID_SEARCH_CITIZEN", "Citizens cannot search by IDs");
}
```

### 9.3 Multi-Tenancy & Data Isolation

**Tenant-Based Data Isolation:**
- Every request requires `tenantId`
- Database queries filter by `tenantId`
- Central instance mode uses schema-level isolation

**Schema Resolution:**
```java
// For tenant "pb.amritsar":
String query = "SELECT * FROM %s.eg_hrms_employee WHERE tenantid = ?";
query = multiStateInstanceUtil.replaceSchemaPlaceholder(query, "pb.amritsar");
// Result: "SELECT * FROM pb.eg_hrms_employee WHERE tenantid = ?"
```

**Hierarchy:**
- State-level: `pb` (schema name)
- ULB-level: `pb.amritsar` (data filter)

### 9.4 Sensitive Data Handling

**Password Security:**
- Passwords auto-generated using entropy sources
- Sent to user only once via SMS/email
- Immediately set to null after notification
- Not persisted in HRMS (only in egov-user encrypted storage)

**Mobile Number Uniqueness:**
- Mobile numbers are unique identifiers
- Used for authentication in egov-user
- Auto-generation if not provided (for system-generated users)

**Data Encryption:**
- Passwords encrypted by egov-user service
- HRMS does not store sensitive credentials

**ABAC Decryption:**
```properties
decryption.abac.enable=false
```
- Attribute-Based Access Control for decryption
- Can be enabled for field-level encryption scenarios

### 9.5 Input Validation & XSS Prevention

**Custom Annotations:**
```java
@CustomSafeHtml  // Prevents XSS attacks
@Size(max = 250)
private String code;
```

**Validation Framework:**
- Jakarta Bean Validation (`@Valid`, `@NotNull`, `@Size`)
- Custom validators in `EmployeeValidator`
- HTML sanitization via `@CustomSafeHtml`

**SQL Injection Prevention:**
- Parameterized queries via JDBC PreparedStatements
- No string concatenation in SQL
- Query builder uses parameter binding

---

## 10. Migration Guidance for Go

### 10.1 Structural Mapping

**Java → Go Package Structure:**

| Java Package | Go Equivalent | Notes |
|--------------|---------------|-------|
| `org.egov.hrms.model` | `model/` | Use Go structs with JSON tags |
| `org.egov.hrms.service` | `service/` | Service interfaces and implementations |
| `org.egov.hrms.repository` | `repository/` | Database access layer |
| `org.egov.hrms.web.controller` | `handler/` or `controller/` | HTTP handlers |
| `org.egov.hrms.web.validator` | `validator/` | Validation logic |
| `org.egov.hrms.producer` | `producer/` or `kafka/` | Kafka producers |
| `org.egov.hrms.consumer` | `consumer/` or `kafka/` | Kafka consumers |
| `org.egov.hrms.config` | `config/` | Configuration management |
| `org.egov.hrms.utils` | `util/` | Helper functions |

### 10.2 Idiomatic Go Replacements

#### Dependency Injection
**Java (Spring):**
```java
@Autowired
private EmployeeService employeeService;
```

**Go (Manual DI / Wire):**
```go
type EmployeeController struct {
    employeeService service.EmployeeService
}

func NewEmployeeController(employeeService service.EmployeeService) *EmployeeController {
    return &EmployeeController{
        employeeService: employeeService,
    }
}
```

**Recommendation:** Use Google Wire for compile-time dependency injection

---

#### HTTP Routing
**Java (Spring MVC):**
```java
@PostMapping("/employees/_create")
public ResponseEntity<?> create(@RequestBody EmployeeRequest request) { ... }
```

**Go (Chi/Gin/Gorilla):**
```go
// Using Chi router
r.Post("/employees/_create", func(w http.ResponseWriter, r *http.Request) {
    var req model.EmployeeRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        // Handle error
    }
    // Handle request
})
```

**Recommendation:** Use Chi router for compatibility with DIGIT patterns

---

#### Context Propagation
**Java:**
Uses thread-local storage and Spring's `SecurityContextHolder`

**Go:**
```go
import "context"

func (s *EmployeeService) Create(ctx context.Context, req *model.EmployeeRequest) (*model.EmployeeResponse, error) {
    // Extract tenant from context
    tenantID := ctx.Value("tenantId").(string)

    // Extract user info
    userInfo := ctx.Value("userInfo").(*model.UserInfo)

    // Use context for downstream calls
    user, err := s.userService.CreateUser(ctx, userReq)
}
```

**Key Changes:**
- Pass `context.Context` as first parameter to all service methods
- Store request-scoped data (tenant, user info, correlation ID) in context
- Use context for cancellation, timeouts, and distributed tracing

---

#### Database Access
**Java (JDBC):**
```java
List<Employee> employees = jdbcTemplate.query(query, preparedStmtList.toArray(), rowMapper);
```

**Go (pgx/sqlx):**
```go
// Using pgx
rows, err := db.Query(ctx, query, args...)
if err != nil {
    return nil, err
}
defer rows.Close()

var employees []model.Employee
for rows.Next() {
    var emp model.Employee
    err := rows.Scan(&emp.ID, &emp.UUID, &emp.Code, /* ... */)
    if err != nil {
        return nil, err
    }
    employees = append(employees, emp)
}
```

**Recommendation:**
- Use `pgx` for high-performance PostgreSQL access
- Use `sqlx` for convenience if needed
- Implement proper connection pooling

---

#### Kafka Integration
**Java (Spring Kafka):**
```java
@Autowired
private KafkaTemplate<String, Object> kafkaTemplate;

kafkaTemplate.send(topic, value);
```

**Go (Confluent Kafka / Sarama):**
```go
// Using Sarama
producer, err := sarama.NewSyncProducer(brokers, config)
if err != nil {
    return err
}
defer producer.Close()

msg := &sarama.ProducerMessage{
    Topic: topic,
    Value: sarama.ByteEncoder(jsonData),
}

partition, offset, err := producer.SendMessage(msg)
```

**Recommendation:**
- Use Sarama for Kafka (most mature Go library)
- Implement producer pool for concurrent publishing
- Use context for graceful shutdown

---

#### Configuration Management
**Java (Spring Boot):**
```java
@Value("${egov.user.host}")
private String userHost;
```

**Go (Viper):**
```go
import "github.com/spf13/viper"

type Config struct {
    UserHost string `mapstructure:"egov.user.host"`
    MDMSHost string `mapstructure:"egov.mdms.host"`
}

func LoadConfig() (*Config, error) {
    viper.SetConfigFile(".env")
    viper.AutomaticEnv()

    var config Config
    if err := viper.Unmarshal(&config); err != nil {
        return nil, err
    }
    return &config, nil
}
```

---

#### Error Handling
**Java:**
```java
throw new CustomException(errorMap);
```

**Go:**
```go
type CustomError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}

func (e *CustomError) Error() string {
    return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// In service
if !isValid {
    return nil, &CustomError{
        Code:    "HRMS_INVALID_DEPT_CODE",
        Message: "Department code is invalid",
    }
}

// In handler
if err != nil {
    var customErr *CustomError
    if errors.As(err, &customErr) {
        // Return structured error response
    }
}
```

---

#### Validation
**Java (Bean Validation):**
```java
@Valid
@NotNull
@Size(max = 250)
private String tenantId;
```

**Go (validator):**
```go
import "github.com/go-playground/validator/v10"

type Employee struct {
    TenantID string `json:"tenantId" validate:"required,max=250"`
    Code     string `json:"code" validate:"max=256"`
}

validate := validator.New()
if err := validate.Struct(employee); err != nil {
    // Handle validation errors
}
```

---

### 10.3 Concurrency Patterns

**Key Go Advantage:** Native concurrency via goroutines

**Example: Parallel External Service Calls**
```go
func (s *EmployeeService) Search(ctx context.Context, criteria *SearchCriteria) (*EmployeeResponse, error) {
    var wg sync.WaitGroup
    var usersMu sync.Mutex

    users := make(map[string]*User)
    errChan := make(chan error, 1)

    // Fetch users concurrently
    if len(criteria.Names) > 0 {
        for _, name := range criteria.Names {
            wg.Add(1)
            go func(name string) {
                defer wg.Done()

                userResp, err := s.userService.SearchByName(ctx, name)
                if err != nil {
                    select {
                    case errChan <- err:
                    default:
                    }
                    return
                }

                usersMu.Lock()
                for _, u := range userResp.Users {
                    users[u.UUID] = u
                }
                usersMu.Unlock()
            }(name)
        }
    }

    wg.Wait()
    close(errChan)

    if err := <-errChan; err != nil {
        return nil, err
    }

    // Continue with employee search...
}
```

**Recommendation:**
- Use goroutines for I/O-bound operations (API calls, DB queries)
- Always pass context for cancellation
- Use sync.WaitGroup for coordination
- Use channels for error propagation

---

### 10.4 Struct Design

**Java Lombok:**
```java
@Builder
@Getter
@Setter
@AllArgsConstructor
@NoArgsConstructor
public class Employee {
    private Long id;
    private String uuid;
    private String code;
}
```

**Go:**
```go
type Employee struct {
    ID                 int64                     `json:"id,omitempty"`
    UUID               string                    `json:"uuid"`
    Code               string                    `json:"code,omitempty"`
    EmployeeStatus     string                    `json:"employeeStatus,omitempty"`
    EmployeeType       string                    `json:"employeeType" validate:"required"`
    DateOfAppointment  *int64                    `json:"dateOfAppointment,omitempty"`
    Jurisdictions      []Jurisdiction            `json:"jurisdictions" validate:"required,min=1,max=50"`
    Assignments        []Assignment              `json:"assignments,omitempty"`
    ServiceHistory     []ServiceHistory          `json:"serviceHistory,omitempty"`
    Education          []EducationalQualification `json:"education,omitempty"`
    Tests              []DepartmentalTest        `json:"tests,omitempty"`
    Documents          []EmployeeDocument        `json:"documents,omitempty"`
    DeactivationDetails []DeactivationDetails    `json:"deactivationDetails,omitempty"`
    ReactivationDetails []ReactivationDetails    `json:"reactivationDetails,omitempty"`
    TenantID           string                    `json:"tenantId" validate:"required,max=250"`
    IsActive           *bool                     `json:"IsActive,omitempty"`
    ReActivateEmployee *bool                     `json:"reActivateEmployee,omitempty"`
    User               User                      `json:"user" validate:"required"`
    AuditDetails       AuditDetails              `json:"auditDetails,omitempty"`
}
```

**Key Patterns:**
- Use pointers for nullable fields (`*int64`, `*bool`)
- Use `omitempty` for optional JSON fields
- Add validation tags for go-playground/validator
- Use slices for collections (not arrays)

---

### 10.5 Database Transaction Management

**Java:**
```java
@Transactional
public void updateEmployee(Employee employee) { ... }
```

**Go (pgx):**
```go
func (r *EmployeeRepository) Update(ctx context.Context, emp *Employee) error {
    tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
    if err != nil {
        return err
    }
    defer tx.Rollback(ctx)

    // Execute multiple statements
    _, err = tx.Exec(ctx, updateEmployeeQuery, emp.ID, emp.Code)
    if err != nil {
        return err
    }

    for _, assignment := range emp.Assignments {
        _, err = tx.Exec(ctx, updateAssignmentQuery, assignment.ID, /* ... */)
        if err != nil {
            return err
        }
    }

    return tx.Commit(ctx)
}
```

---

### 10.6 Testing Strategy

**Unit Testing:**
```go
func TestEmployeeService_Create(t *testing.T) {
    // Use testify for assertions
    mockRepo := new(mocks.EmployeeRepository)
    mockUserSvc := new(mocks.UserService)

    svc := NewEmployeeService(mockRepo, mockUserSvc)

    ctx := context.Background()
    req := &EmployeeRequest{ /* ... */ }

    mockUserSvc.On("CreateUser", ctx, mock.Anything).Return(&UserResponse{}, nil)
    mockRepo.On("Create", ctx, mock.Anything).Return(nil)

    resp, err := svc.Create(ctx, req)

    assert.NoError(t, err)
    assert.NotNil(t, resp)
    mockUserSvc.AssertExpectations(t)
}
```

**Recommendation:**
- Use `testify/mock` for mocking
- Use `testify/assert` for assertions
- Use table-driven tests for multiple scenarios
- Use `httptest` for integration testing

---

### 10.7 Project Structure Recommendation

```
egov-hrms-go/
├── cmd/
│   └── server/
│       └── main.go              # Entry point
├── internal/
│   ├── handler/                 # HTTP handlers
│   │   └── employee_handler.go
│   ├── service/                 # Business logic
│   │   ├── employee_service.go
│   │   ├── user_service.go
│   │   └── idgen_service.go
│   ├── repository/              # Data access
│   │   ├── employee_repository.go
│   │   └── query_builder.go
│   ├── validator/               # Validation
│   │   └── employee_validator.go
│   ├── kafka/                   # Kafka producers/consumers
│   │   ├── producer.go
│   │   └── consumer.go
│   ├── model/                   # Domain models
│   │   ├── employee.go
│   │   ├── assignment.go
│   │   └── ...
│   └── util/                    # Utilities
│       ├── constants.go
│       └── helpers.go
├── pkg/                         # Reusable packages
│   ├── config/
│   ├── db/
│   └── httpclient/
├── migrations/                  # Database migrations (Goose/golang-migrate)
├── config/
│   └── config.yaml
├── go.mod
└── go.sum
```

---

### 10.8 Performance Optimizations

**Connection Pooling:**
```go
config, _ := pgxpool.ParseConfig(connString)
config.MaxConns = 100
config.MinConns = 10
config.MaxConnLifetime = time.Hour
config.MaxConnIdleTime = 30 * time.Minute

pool, err := pgxpool.NewWithConfig(context.Background(), config)
```

**HTTP Client Pooling:**
```go
var httpClient = &http.Client{
    Timeout: 30 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}
```

**Struct Optimization:**
- Order fields by size (largest first) to minimize padding
- Use sync.Pool for frequently allocated objects
- Use string interning for repeated strings (tenant IDs, codes)

---

### 10.9 Middleware Pattern

**Go Implementation:**
```go
// Middleware for extracting RequestInfo
func RequestInfoMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        var wrapper struct {
            RequestInfo model.RequestInfo `json:"RequestInfo"`
        }

        if err := json.NewDecoder(r.Body).Decode(&wrapper); err != nil {
            // Handle error
        }

        // Store in context
        ctx := context.WithValue(r.Context(), "requestInfo", wrapper.RequestInfo)
        ctx = context.WithValue(ctx, "userInfo", wrapper.RequestInfo.UserInfo)

        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// Usage
r := chi.NewRouter()
r.Use(RequestInfoMiddleware)
r.Use(AuthMiddleware)
r.Use(LoggingMiddleware)
```

---

### 10.10 Critical Considerations

**Memory Management:**
- Go doesn't have try-with-resources; use `defer` for cleanup
- Close database connections, HTTP response bodies, file handles
- Watch for goroutine leaks (always provide exit condition)

**Nil Checks:**
- Java NPE → Go panic on nil pointer dereference
- Always check for nil before dereferencing pointers
- Use nil-safe accessors or helper functions

**Slice Operations:**
- Slices have capacity; pre-allocate when size is known: `make([]Employee, 0, expectedSize)`
- Avoid slice append in tight loops; pre-allocate

**Error Wrapping:**
```go
import "fmt"

if err != nil {
    return fmt.Errorf("failed to create user: %w", err)
}
```

**Graceful Shutdown:**
```go
func main() {
    srv := &http.Server{Addr: ":8080"}

    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("listen: %s\n", err)
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        log.Fatal("Server forced to shutdown:", err)
    }
}
```

---

## 11. Future Enhancements

### 11.1 Modularization Opportunities

**Current Limitation:** Monolithic service handling all HRMS operations

**Proposed Decomposition:**
1. **Employee Master Service**: Core employee CRUD
2. **Assignment Service**: Assignment management with workflow
3. **Document Service**: Document upload and management
4. **Notification Service**: Dedicated notification handling
5. **Analytics Service**: Employee metrics and reporting

**Benefits:**
- Independent scaling
- Technology diversity
- Fault isolation
- Clearer ownership

---

### 11.2 Performance Improvements

**Database Optimization:**
- Add database-level caching (Redis) for frequently accessed employees
- Implement read replicas for search operations
- Add materialized views for employee counts and aggregations
- Optimize row mapper to reduce object allocations

**Query Optimization:**
- Current search uses LEFT JOINs; consider separate queries + in-memory join for large result sets
- Add database query hints for complex searches
- Implement cursor-based pagination for large datasets
- Add database query caching for repeated searches

**API Improvements:**
- Implement field filtering (GraphQL-style) to reduce payload size
- Add ETag-based caching for employee searches
- Implement batch endpoints for bulk operations
- Add streaming API for large result sets

---

### 11.3 Scalability Enhancements

**Horizontal Scaling:**
- Service is stateless; can scale horizontally
- Add load balancing with session affinity (none needed)
- Implement distributed tracing (Jaeger/Zipkin)

**Database Sharding:**
- Shard by tenantId for multi-tenant deployments
- Use tenant-level read replicas

**Kafka Scaling:**
- Increase partition count for Kafka topics
- Implement consumer groups for parallel processing
- Add dead letter queues for failed events

---

### 11.4 Feature Additions

**Advanced Search:**
- Full-text search (Elasticsearch integration)
- Fuzzy matching for employee names
- Geo-spatial search for jurisdiction-based filtering
- Advanced filters (date ranges, multi-select)

**Workflow Integration:**
- Approval workflows for employee creation/updates
- Multi-stage deactivation/reactivation approvals
- Assignment change approvals

**Audit & Compliance:**
- Detailed audit trail with change tracking
- Version history for employee records
- Compliance reporting (GDPR, data retention)

**Analytics & Reporting:**
- Employee demographics dashboards
- Department-wise employee distribution
- Attrition analysis
- Role-based access analytics

**Integration Enhancements:**
- Attendance system integration
- Payroll system integration
- Leave management system integration
- Performance management integration

---

### 11.5 Code Quality & Maintainability

**Go Migration Improvements:**
- Implement clean architecture (domain-driven design)
- Add comprehensive unit and integration tests (target: 80% coverage)
- Implement API versioning (/v1/, /v2/)
- Add OpenAPI/Swagger specification
- Implement feature flags for gradual rollout

**DevOps:**
- Add Kubernetes health checks (liveness/readiness)
- Implement circuit breakers for external service calls
- Add distributed tracing and metrics (Prometheus)
- Implement automated database migrations
- Add chaos engineering tests

**Documentation:**
- Generate API docs from code (swag/go-swagger)
- Add code examples and tutorials
- Create runbooks for operations
- Document deployment architecture

---

## Summary

The **eGov-HRMS** service is a comprehensive employee management platform that:

1. **Manages the complete employee lifecycle** from onboarding to deactivation
2. **Integrates deeply** with DIGIT ecosystem services (user, MDMS, ID gen, notifications)
3. **Follows event-driven architecture** using Kafka for asynchronous processing
4. **Implements multi-tenancy** with tenant-aware data isolation
5. **Provides flexible search** with multiple criteria and pagination
6. **Enforces strict validation** for data consistency and integrity
7. **Supports dual user management** (egov-user and Individual service)

**For Go Migration:**
- Leverage Go's concurrency for parallel external service calls
- Use idiomatic patterns (context, error handling, middleware)
- Implement proper connection pooling and resource management
- Maintain compatibility with existing DIGIT contracts
- Focus on performance optimization and clean architecture
- Ensure comprehensive testing and observability

This design document provides a complete blueprint for understanding and migrating the HRMS service to Go while maintaining functional parity and enabling future enhancements.

---

**Document Version:** 1.0
**Last Updated:** 2025-10-06
**Author:** System Analysis based on Java Codebase v1.4.0
