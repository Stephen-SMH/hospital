# Hospital Middleware System

A robust Go-based hospital middleware system that provides secure APIs for staff authentication and patient search functionality with multi-tenant architecture and hospital-based data isolation.

## 📋 Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Features](#features)
- [Quick Start](#quick-start)
- [API Documentation](#api-documentation)
- [Database Schema](#database-schema)
- [Development Guide](#development-guide)
- [Testing](#testing)
- [Deployment](#deployment)
- [Configuration](#configuration)
- [Security](#security)
- [Troubleshooting](#troubleshooting)

## 🏥 Overview

The Hospital Middleware System is a RESTful API service built with Go and Gin framework that provides:

- **Staff Authentication**: Secure staff registration and login with hospital-based access control
- **Patient Search**: Advanced patient search functionality with multiple search criteria
- **Multi-tenant Architecture**: Hospital-based data isolation ensuring data privacy
- **Scalable Design**: Microservices-ready architecture with Docker containerization

### Key Technologies

- **Backend**: Go 1.20+ with Gin web framework
- **Database**: PostgreSQL 15 with connection pooling
- **Containerization**: Docker & Docker Compose
- **Reverse Proxy**: Nginx with CORS support
- **Testing**: Testify framework with comprehensive unit tests

## 🏗️ Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Client Apps   │    │   Nginx Proxy   │    │   Go API       │
│                 │◄──►│   (Port 80)     │◄──►│   (Port 8080)  │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                                       │
                                                       ▼
                                              ┌─────────────────┐
                                              │   PostgreSQL    │
                                              │   (Port 5432)   │
                                              └─────────────────┘
```

### Project Structure

```
hospital-middleware/
├── cmd/
│   └── main.go                    # Application entry point
├── config/
│   └── config.go                  # Database configuration
├── controllers/
│   ├── auth_controller.go         # Staff authentication APIs
│   ├── auth_controller_test.go    # Authentication unit tests
│   ├── patient_controller.go      # Patient search API
│   └── patient_controller_test.go # Patient search unit tests
├── models/
│   ├── patient.go                 # Patient data model
│   └── staff.go                   # Staff data model
├── routes/
│   └── route.go                   # API route definitions
├── middlewares/                   # Authentication middleware
├── utils/                         # Utility functions
├── docker-compose.yml             # Docker services configuration
├── Dockerfile                     # Go application container
├── nginx.conf                     # Nginx reverse proxy config
├── init.sql                       # Database initialization
├── go.mod                         # Go module dependencies
├── go.sum                         # Go module checksums
└── README.md                      # This documentation
```

## ✨ Features

### 🔐 Authentication & Authorization

- Staff registration with hospital association
- Secure login with credential validation
- Hospital-based access control
- Multi-tenant data isolation

### 👥 Patient Management

- Advanced patient search with multiple criteria
- Support for both Thai and English names
- Flexible search parameters (national ID, passport, name, etc.)
- Hospital-scoped patient data access

### 🏥 Multi-tenant Architecture

- Hospital-based data isolation
- Secure data access boundaries
- Scalable tenant management

### 🐳 Containerization

- Docker containerization for easy deployment
- Docker Compose for multi-service orchestration
- Nginx reverse proxy with CORS support
- PostgreSQL database container

### 🧪 Testing

- Comprehensive unit tests with mocking
- Test coverage for all API endpoints
- Mock database for isolated testing

## 🚀 Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.20+ (for local development)
- PostgreSQL 15+ (for local development)

### Using Docker Compose (Recommended)

1. **Clone the repository**

   ```bash
   git clone <repository-url>
   cd hospital-middleware
   ```

2. **Start all services**

   ```bash
   docker-compose up -d
   ```

3. **Verify the deployment**

   ```bash
   # Check if all containers are running
   docker-compose ps

   # Check API health
   curl http://localhost/health
   ```

4. **Access the API**
   - API Base URL: `http://localhost`
   - Health Check: `http://localhost/health`

### Manual Setup (Development)

1. **Install dependencies**

   ```bash
   go mod download
   ```

2. **Set up PostgreSQL**

   ```bash
   # Start PostgreSQL
   docker run -d --name postgres-dev \
     -e POSTGRES_DB=hospital_middleware \
     -e POSTGRES_USER=postgres \
     -e POSTGRES_PASSWORD=password \
     -p 5432:5432 \
     postgres:15

   # Initialize database
   docker exec -i postgres-dev psql -U postgres -d hospital_middleware < init.sql
   ```

3. **Set environment variables**

   ```bash
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=postgres
   export DB_PASSWORD=password
   export DB_NAME=hospital_middleware
   ```

4. **Run the application**
   ```bash
   go run cmd/main.go
   ```

## 📚 API Documentation

### Base URL

```
http://localhost
```

### Authentication Endpoints

#### Create Staff Member

Creates a new staff member with hospital association.

- **Endpoint:** `POST /staff/create`
- **Content-Type:** `application/json`
- **Request Body:**
  ```json
  {
  	"username": "doctor1",
  	"password": "password123",
  	"hospital": "General Hospital"
  }
  ```
- **Response (201 Created):**
  ```json
  {
  	"message": "Staff created"
  }
  ```
- **Response (400 Bad Request):**
  ```json
  {
  	"error": "Invalid input"
  }
  ```
- **Response (500 Internal Server Error):**
  ```json
  {
  	"error": "Failed to create staff"
  }
  ```

#### Staff Login

Authenticates staff member and returns access token.

- **Endpoint:** `POST /staff/login`
- **Content-Type:** `application/json`
- **Request Body:**
  ```json
  {
  	"username": "doctor1",
  	"password": "password123",
  	"hospital": "General Hospital"
  }
  ```
- **Response (200 OK):**
  ```json
  {
  	"token": "Bearer faketoken",
  	"hospital": "General Hospital"
  }
  ```
- **Response (400 Bad Request):**
  ```json
  {
  	"error": "Invalid input"
  }
  ```
- **Response (401 Unauthorized):**
  ```json
  {
  	"error": "Invalid credentials"
  }
  ```

### Patient Search Endpoints

#### Search Patients

Searches for patients based on multiple criteria with hospital-based access control.

- **Endpoint:** `GET /patient/search`
- **Headers:** `Hospital: <hospital_name>` (Required)
- **Query Parameters (all optional):**

  - `national_id`: National ID number (exact match)
  - `passport_id`: Passport ID (exact match)
  - `first_name`: First name (Thai or English, partial match)
  - `middle_name`: Middle name (Thai or English, partial match)
  - `last_name`: Last name (Thai or English, partial match)
  - `date_of_birth`: Date of birth (YYYY-MM-DD format)
  - `phone_number`: Phone number (exact match)
  - `email`: Email address (exact match)

- **Example Request:**

  ```bash
  curl -X GET "http://localhost/patient/search?national_id=1234567890123" \
    -H "Hospital: General Hospital"
  ```

- **Response (200 OK):**

  ```json
  {
  	"message": "Patients found",
  	"count": 1,
  	"patients": [
  		{
  			"ID": 1,
  			"FirstNameTH": { "String": "สมชาย", "Valid": true },
  			"MiddleNameTH": { "String": "ใจดี", "Valid": true },
  			"LastNameTH": { "String": "สุขสันต์", "Valid": true },
  			"FirstNameEN": { "String": "Somchai", "Valid": true },
  			"MiddleNameEN": { "String": "Jaidee", "Valid": true },
  			"LastNameEN": { "String": "Suksan", "Valid": true },
  			"DateOfBirth": { "Time": "1985-03-15T00:00:00Z", "Valid": true },
  			"PatientHN": { "String": "HN001", "Valid": true },
  			"NationalID": { "String": "1234567890123", "Valid": true },
  			"PassportID": { "String": "", "Valid": false },
  			"PhoneNumber": { "String": "0812345678", "Valid": true },
  			"Email": { "String": "somchai@email.com", "Valid": true },
  			"Gender": { "String": "M", "Valid": true },
  			"Hospital": "General Hospital"
  		}
  	]
  }
  ```

- **Response (401 Unauthorized):**

  ```json
  {
  	"error": "Hospital header required"
  }
  ```

- **Response (500 Internal Server Error):**
  ```json
  {
  	"error": "Database query failed",
  	"details": "error details"
  }
  ```

### Search Examples

#### Search by National ID

```bash
curl -X GET "http://localhost/patient/search?national_id=1234567890123" \
  -H "Hospital: General Hospital"
```

#### Search by Name (Partial Match)

```bash
curl -X GET "http://localhost/patient/search?first_name=สมชาย" \
  -H "Hospital: General Hospital"
```

#### Search by Multiple Criteria

```bash
curl -X GET "http://localhost/patient/search?first_name=John&date_of_birth=1978-11-08" \
  -H "Hospital: City Medical Center"
```

#### Search by Passport ID

```bash
curl -X GET "http://localhost/patient/search?passport_id=A12345678" \
  -H "Hospital: City Medical Center"
```

## 🗄️ Database Schema

### Staff Table

```sql
CREATE TABLE staff (
    id SERIAL PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    hospital VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

**Fields:**

- `id`: Unique identifier (auto-increment)
- `username`: Staff username (unique)
- `password`: Staff password (should be hashed in production)
- `hospital`: Hospital name for multi-tenant isolation
- `created_at`: Timestamp of record creation

### Patient Table

```sql
CREATE TABLE patient (
    id SERIAL PRIMARY KEY,
    first_name_th VARCHAR(255),
    middle_name_th VARCHAR(255),
    last_name_th VARCHAR(255),
    first_name_en VARCHAR(255),
    middle_name_en VARCHAR(255),
    last_name_en VARCHAR(255),
    date_of_birth DATE,
    patient_hn VARCHAR(255),
    national_id VARCHAR(50),
    passport_id VARCHAR(50),
    phone_number VARCHAR(50),
    email VARCHAR(255),
    gender CHAR(1),
    hospital VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

**Fields:**

- `id`: Unique identifier (auto-increment)
- `first_name_th/middle_name_th/last_name_th`: Thai name components
- `first_name_en/middle_name_en/last_name_en`: English name components
- `date_of_birth`: Patient's date of birth
- `patient_hn`: Hospital number
- `national_id`: Thai national ID
- `passport_id`: Passport ID for foreign patients
- `phone_number`: Contact phone number
- `email`: Email address
- `gender`: Gender (M/F)
- `hospital`: Hospital name for multi-tenant isolation
- `created_at`: Timestamp of record creation

### Sample Data

The system includes sample data for testing:

**Staff:**

- Username: `admin`, Password: `password123`, Hospital: `General Hospital`
- Username: `doctor1`, Password: `password123`, Hospital: `City Medical Center`

**Patients:**

- Thai patients with national IDs in `General Hospital`
- Foreign patients with passport IDs in `City Medical Center`

## 🛠️ Development Guide

### Project Setup

1. **Clone and navigate to project**

   ```bash
   git clone <repository-url>
   cd hospital-middleware
   ```

2. **Install Go dependencies**

   ```bash
   go mod download
   ```

3. **Set up development database**

   ```bash
   # Start PostgreSQL
   docker run -d --name postgres-dev \
     -e POSTGRES_DB=hospital_middleware \
     -e POSTGRES_USER=postgres \
     -e POSTGRES_PASSWORD=password \
     -p 5432:5432 \
     postgres:15

   # Initialize database
   docker exec -i postgres-dev psql -U postgres -d hospital_middleware < init.sql
   ```

4. **Set environment variables**

   ```bash
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=postgres
   export DB_PASSWORD=password
   export DB_NAME=hospital_middleware
   ```

5. **Run the application**
   ```bash
   go run cmd/main.go
   ```

### Code Structure

#### Controllers

- `auth_controller.go`: Handles staff authentication
- `patient_controller.go`: Handles patient search functionality

#### Models

- `staff.go`: Staff data structure
- `patient.go`: Patient data structure with nullable fields

#### Configuration

- `config.go`: Database connection and environment configuration

#### Routes

- `route.go`: API route definitions and middleware setup

### Adding New Features

1. **Create new model** (if needed)

   ```go
   // models/new_model.go
   package models

   type NewModel struct {
       ID   int    `json:"id"`
       Name string `json:"name"`
   }
   ```

2. **Create controller**

   ```go
   // controllers/new_controller.go
   package controllers

   func NewHandler(db *sql.DB) gin.HandlerFunc {
       return func(c *gin.Context) {
           // Implementation
       }
   }
   ```

3. **Add route**

   ```go
   // routes/route.go
   r.GET("/new-endpoint", controllers.NewHandler(db))
   ```

4. **Write tests**
   ```go
   // controllers/new_controller_test.go
   func TestNewHandler(t *testing.T) {
       // Test implementation
   }
   ```

## 🧪 Testing

### Running Tests

```bash
# Run all tests
go test ./controllers/... -v

# Run specific test file
go test ./controllers/auth_controller_test.go -v

# Run specific test function
go test ./controllers/ -run TestCreateStaff -v

# Run with coverage
go test ./controllers/... -cover
```

### Test Structure

The project uses:

- **Testify**: Testing framework with assertions
- **Mock Database**: Isolated testing without real database
- **Gin Test Mode**: HTTP testing utilities

### Example Test

```go
func TestCreateStaff(t *testing.T) {
    // Test cases for staff creation
    tests := []struct {
        name           string
        requestBody    map[string]interface{}
        expectedStatus int
        expectedBody   map[string]interface{}
        mockSetup      func(*MockDB)
    }{
        // Test cases...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

### Test Coverage

Current test coverage includes:

- ✅ Staff creation (success and failure cases)
- ✅ Staff login (success and failure cases)
- ✅ Input validation
- ✅ Database error handling
- ✅ Mock database integration

## 🚀 Deployment

### Docker Deployment

1. **Build and start services**

   ```bash
   docker-compose up -d --build
   ```

2. **Check service status**

   ```bash
   docker-compose ps
   ```

3. **View logs**

   ```bash
   # All services
   docker-compose logs

   # Specific service
   docker-compose logs api
   ```

### Production Considerations

1. **Environment Variables**

   ```bash
   # Production database
   export DB_HOST=production-db-host
   export DB_PORT=5432
   export DB_USER=prod_user
   export DB_PASSWORD=secure_password
   export DB_NAME=hospital_prod
   ```

2. **Security**

   - Use strong passwords
   - Enable SSL for database connections
   - Implement proper JWT authentication
   - Add rate limiting
   - Use HTTPS in production

3. **Monitoring**
   - Add health check endpoints
   - Implement logging
   - Set up monitoring and alerting

### Scaling

The application can be scaled horizontally:

```yaml
# docker-compose.yml
services:
  api:
    image: hospital-api
    deploy:
      replicas: 3
    environment:
      - DB_HOST=postgres
      - DB_POOL_SIZE=10
```

## ⚙️ Configuration

### Environment Variables

| Variable      | Default               | Description       |
| ------------- | --------------------- | ----------------- |
| `DB_HOST`     | `localhost`           | Database host     |
| `DB_PORT`     | `5432`                | Database port     |
| `DB_USER`     | `postgres`            | Database username |
| `DB_PASSWORD` | `password`            | Database password |
| `DB_NAME`     | `hospital_middleware` | Database name     |

### Docker Configuration

#### Services

- **PostgreSQL**: Database service with persistent volume
- **API**: Go application with environment configuration
- **Nginx**: Reverse proxy with CORS and load balancing

#### Networks

- **hospital_network**: Internal network for service communication

#### Volumes

- **postgres_data**: Persistent PostgreSQL data storage

### Nginx Configuration

The Nginx configuration includes:

- Reverse proxy to Go API
- CORS headers for cross-origin requests
- Load balancing capabilities
- Static file serving (if needed)

## 🔒 Security

### Current Security Features

- **Hospital-based data isolation**: Staff can only access patients from their own hospital
- **Multi-tenant architecture**: Each hospital's data is completely separated
- **Input validation**: All API inputs are validated
- **Error handling**: Comprehensive error handling with appropriate HTTP status codes
- **SQL injection prevention**: Parameterized queries

### Security Recommendations

1. **Authentication**

   - Implement proper JWT tokens
   - Add password hashing (bcrypt)
   - Implement session management

2. **Authorization**

   - Add role-based access control
   - Implement API key authentication
   - Add request rate limiting

3. **Data Protection**

   - Encrypt sensitive data at rest
   - Use HTTPS for all communications
   - Implement audit logging

4. **Infrastructure**
   - Use secrets management
   - Implement network security
   - Regular security updates

## 🐛 Troubleshooting

### Common Issues

#### Database Connection Issues

**Problem**: Application can't connect to database

```bash
# Check if PostgreSQL is running
docker-compose ps postgres

# Check database logs
docker-compose logs postgres

# Test database connection
docker exec -it hospital_postgres psql -U postgres -d hospital_middleware
```

**Solution**: Ensure PostgreSQL container is running and accessible

#### API Not Responding

**Problem**: API endpoints return 502 Bad Gateway

```bash
# Check API container status
docker-compose ps api

# Check API logs
docker-compose logs api

# Test API directly
curl http://localhost:8080/staff/create
```

**Solution**: Check API logs for errors and restart if needed

#### CORS Issues

**Problem**: Frontend can't access API due to CORS

```bash
# Check Nginx configuration
docker-compose logs nginx

# Test with curl
curl -H "Origin: http://localhost:3000" \
  -H "Access-Control-Request-Method: POST" \
  -H "Access-Control-Request-Headers: Content-Type" \
  -X OPTIONS http://localhost/staff/create
```

**Solution**: Verify Nginx CORS configuration

### Debugging

#### Enable Debug Logging

```bash
# Set Gin to debug mode
export GIN_MODE=debug

# Restart API container
docker-compose restart api
```

#### Database Debugging

```bash
# Connect to database
docker exec -it hospital_postgres psql -U postgres -d hospital_middleware

# Check tables
\dt

# Check sample data
SELECT * FROM staff LIMIT 5;
SELECT * FROM patient LIMIT 5;
```

#### API Testing

```bash
# Test staff creation
curl -X POST http://localhost/staff/create \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"test","hospital":"Test Hospital"}'

# Test patient search
curl -X GET "http://localhost/patient/search?national_id=1234567890123" \
  -H "Hospital: General Hospital"
```

### Performance Issues

#### Database Performance

```sql
-- Check slow queries
SELECT query, calls, total_time, mean_time
FROM pg_stat_statements
ORDER BY mean_time DESC;

-- Check table sizes
SELECT schemaname, tablename, attname, n_distinct, correlation
FROM pg_stats
WHERE tablename = 'patient';
```

#### API Performance

```bash
# Monitor API response times
curl -w "@curl-format.txt" -o /dev/null -s "http://localhost/patient/search"

# Check container resource usage
docker stats hospital_api
```

## 📝 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📞 Support

For support and questions:

- Create an issue in the repository
- Contact the development team
- Check the troubleshooting section above

---

**Note**: This is a development system. For production use, ensure proper security measures are implemented including JWT authentication, password hashing, HTTPS, and comprehensive logging.
