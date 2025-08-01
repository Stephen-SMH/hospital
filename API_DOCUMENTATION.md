# Hospital Middleware API Documentation

## Overview

The Hospital Middleware API provides secure endpoints for staff authentication and patient search functionality. The API follows RESTful principles and uses JSON for data exchange.

**Base URL**: `http://localhost`  
**Content-Type**: `application/json`  
**Authentication**: Header-based hospital identification

## Authentication

### Endpoints

#### Create Staff Member

Creates a new staff member with hospital association.

**Endpoint**: `POST /staff/create`  
**Description**: Register a new staff member in the system

**Request Headers**:

```
Content-Type: application/json
```

**Request Body**:

```json
{
	"username": "doctor1",
	"password": "password123",
	"hospital": "General Hospital"
}
```

**Request Parameters**:
| Parameter | Type | Required | Description |
|-----------|--------|----------|--------------------------------|
| username | string | Yes | Unique username for the staff |
| password | string | Yes | Staff password |
| hospital | string | Yes | Hospital name for isolation |

**Response Codes**:

**201 Created** - Staff created successfully

```json
{
	"message": "Staff created"
}
```

**400 Bad Request** - Invalid input data

```json
{
	"error": "Invalid input"
}
```

**500 Internal Server Error** - Database error

```json
{
	"error": "Failed to create staff"
}
```

**Example Request**:

```bash
curl -X POST http://localhost/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "username": "doctor1",
    "password": "password123",
    "hospital": "General Hospital"
  }'
```

#### Staff Login

Authenticates staff member and returns access token.

**Endpoint**: `POST /staff/login`  
**Description**: Authenticate staff member and get access token

**Request Headers**:

```
Content-Type: application/json
```

**Request Body**:

```json
{
	"username": "doctor1",
	"password": "password123",
	"hospital": "General Hospital"
}
```

**Request Parameters**:
| Parameter | Type | Required | Description |
|-----------|--------|----------|--------------------------------|
| username | string | Yes | Staff username |
| password | string | Yes | Staff password |
| hospital | string | Yes | Hospital name |

**Response Codes**:

**200 OK** - Login successful

```json
{
	"token": "Bearer faketoken",
	"hospital": "General Hospital"
}
```

**400 Bad Request** - Invalid input data

```json
{
	"error": "Invalid input"
}
```

**401 Unauthorized** - Invalid credentials

```json
{
	"error": "Invalid credentials"
}
```

**Example Request**:

```bash
curl -X POST http://localhost/staff/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "doctor1",
    "password": "password123",
    "hospital": "General Hospital"
  }'
```

## Patient Search

### Endpoints

#### Search Patients

Searches for patients based on multiple criteria with hospital-based access control.

**Endpoint**: `GET /patient/search`  
**Description**: Search patients with multiple optional criteria

**Request Headers**:

```
Hospital: <hospital_name> (Required)
```

**Query Parameters** (all optional):
| Parameter | Type | Description | Match Type |
|----------------|--------|------------------------------------------------|------------|
| national_id | string | Thai national ID number | Exact |
| passport_id | string | Passport ID for foreign patients | Exact |
| first_name | string | First name (Thai or English) | Partial |
| middle_name | string | Middle name (Thai or English) | Partial |
| last_name | string | Last name (Thai or English) | Partial |
| date_of_birth | string | Date of birth (YYYY-MM-DD format) | Exact |
| phone_number | string | Phone number | Exact |
| email | string | Email address | Exact |

**Response Codes**:

**200 OK** - Patients found successfully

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

**401 Unauthorized** - Hospital header missing

```json
{
	"error": "Hospital header required"
}
```

**500 Internal Server Error** - Database error

```json
{
	"error": "Database query failed",
	"details": "error details"
}
```

## Search Examples

### Search by National ID

Find patient by Thai national ID:

```bash
curl -X GET "http://localhost/patient/search?national_id=1234567890123" \
  -H "Hospital: General Hospital"
```

### Search by Name (Partial Match)

Find patients by first name (searches both Thai and English names):

```bash
curl -X GET "http://localhost/patient/search?first_name=สมชาย" \
  -H "Hospital: General Hospital"
```

### Search by Multiple Criteria

Find patient by name and date of birth:

```bash
curl -X GET "http://localhost/patient/search?first_name=John&date_of_birth=1978-11-08" \
  -H "Hospital: City Medical Center"
```

### Search by Passport ID

Find foreign patient by passport ID:

```bash
curl -X GET "http://localhost/patient/search?passport_id=A12345678" \
  -H "Hospital: City Medical Center"
```

### Search by Contact Information

Find patient by phone number:

```bash
curl -X GET "http://localhost/patient/search?phone_number=0812345678" \
  -H "Hospital: General Hospital"
```

Find patient by email:

```bash
curl -X GET "http://localhost/patient/search?email=somchai@email.com" \
  -H "Hospital: General Hospital"
```

### Complex Search

Find patient with multiple criteria:

```bash
curl -X GET "http://localhost/patient/search?first_name=สมหญิง&last_name=ใจเย็น&date_of_birth=1990-07-22" \
  -H "Hospital: General Hospital"
```

## Data Models

### Staff Model

```json
{
	"ID": 1,
	"Username": "doctor1",
	"Password": "password123",
	"Hospital": "General Hospital"
}
```

### Patient Model

```json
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
```

## Error Handling

### HTTP Status Codes

| Code | Description           | Usage                             |
| ---- | --------------------- | --------------------------------- |
| 200  | OK                    | Successful GET, POST, PUT, DELETE |
| 201  | Created               | Resource created successfully     |
| 400  | Bad Request           | Invalid input data                |
| 401  | Unauthorized          | Missing or invalid authentication |
| 404  | Not Found             | Resource not found                |
| 500  | Internal Server Error | Server-side error                 |

### Error Response Format

All error responses follow this format:

```json
{
	"error": "Error message description",
	"details": "Additional error details (optional)"
}
```

### Common Error Messages

| Error Message              | Description                          | HTTP Code |
| -------------------------- | ------------------------------------ | --------- |
| "Invalid input"            | Request body validation failed       | 400       |
| "Hospital header required" | Missing Hospital header              | 401       |
| "Invalid credentials"      | Wrong username/password/hospital     | 401       |
| "Failed to create staff"   | Database error during staff creation | 500       |
| "Database query failed"    | Database error during patient search | 500       |

## Rate Limiting

Currently, the API does not implement rate limiting. For production use, consider implementing:

- Request rate limiting per IP
- Rate limiting per hospital
- Burst protection
- API key-based rate limiting

## Security Considerations

### Current Implementation

- Hospital-based data isolation
- Input validation on all endpoints
- Parameterized queries to prevent SQL injection
- Error message sanitization

### Production Recommendations

1. **Authentication**

   - Implement proper JWT tokens
   - Add password hashing (bcrypt)
   - Implement session management
   - Add API key authentication

2. **Authorization**

   - Add role-based access control
   - Implement fine-grained permissions
   - Add audit logging

3. **Data Protection**

   - Encrypt sensitive data at rest
   - Use HTTPS for all communications
   - Implement data masking for sensitive fields

4. **API Security**
   - Add request rate limiting
   - Implement API versioning
   - Add request/response validation
   - Implement CORS properly

## Testing the API

### Using curl

Test staff creation:

```bash
curl -X POST http://localhost/staff/create \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"testpass","hospital":"Test Hospital"}'
```

Test staff login:

```bash
curl -X POST http://localhost/staff/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"testpass","hospital":"Test Hospital"}'
```

Test patient search:

```bash
curl -X GET "http://localhost/patient/search?national_id=1234567890123" \
  -H "Hospital: General Hospital"
```

### Using Postman

1. **Create Staff**

   - Method: POST
   - URL: `http://localhost/staff/create`
   - Headers: `Content-Type: application/json`
   - Body (raw JSON):

   ```json
   {
   	"username": "testuser",
   	"password": "testpass",
   	"hospital": "Test Hospital"
   }
   ```

2. **Login Staff**

   - Method: POST
   - URL: `http://localhost/staff/login`
   - Headers: `Content-Type: application/json`
   - Body (raw JSON):

   ```json
   {
   	"username": "testuser",
   	"password": "testpass",
   	"hospital": "Test Hospital"
   }
   ```

3. **Search Patients**
   - Method: GET
   - URL: `http://localhost/patient/search?national_id=1234567890123`
   - Headers: `Hospital: General Hospital`

## Sample Data

The system includes sample data for testing:

### Sample Staff

- Username: `admin`, Password: `password123`, Hospital: `General Hospital`
- Username: `doctor1`, Password: `password123`, Hospital: `City Medical Center`

### Sample Patients

**General Hospital Patients:**

- Somchai Jaidee Suksan (Thai national ID: 1234567890123)
- Somying Rakdee Jaiyen (Thai national ID: 9876543210987)

**City Medical Center Patients:**

- John Michael Smith (Passport ID: A12345678)
- Mary Ann Johnson (Passport ID: B87654321)

## API Versioning

Currently, the API does not implement versioning. For future releases, consider:

- URL versioning: `/v1/staff/create`
- Header versioning: `API-Version: 1.0`
- Content negotiation versioning

## Support

For API support:

- Check the troubleshooting section in the main README
- Review error messages and status codes
- Test with sample data provided
- Contact the development team for issues
