# Police Training Management API

A RESTful API for managing police officer training records, courses, training sessions, and analytics. Built with Go, this system provides comprehensive training management capabilities with role-based access control, detailed reporting, and analytics features.

## Resources

### ERD Diagram
[Link to ERD Diagram](https://drive.google.com/file/d/11xjV4lrgJ5xBvxsvpSt-wNEki4aaOOQy/view?usp=sharing)

### Demo Video
[Link to YouTube Demo Video](https://www.youtube.com/watch?v=XaX0C0PaafI)

## Table of Contents

- [Features](#features)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Database Setup](#database-setup)
- [Configuration](#configuration)
- [Running the Application](#running-the-application)
- [API Documentation](#api-documentation)
  - [Authentication](#authentication)
  - [Officers](#officers)
  - [Training Courses](#training-courses)
  - [Facilitators](#facilitators)
  - [Training Sessions](#training-sessions)
  - [Officer Training Records](#officer-training-records)
  - [Reports & Analytics](#reports--analytics)
  - [Reference Data](#reference-data)
- [Sample API Requests](#sample-api-requests)
- [Testing](#testing)
- [Resources](#resources)
- [Design Choices](#design-choices)
- [Current Limitations](#current-limitations)
- [Future Improvements](#future-improvements)

## Features

- **Authentication & Authorization**: Token-based authentication with role-based access control
- **User Management**: User registration, activation, and authentication
- **Officer Management**: Complete CRUD operations for officer records
- **Course Management**: Create and manage training courses with categories and credit hours
- **Facilitator Management**: Track and manage training facilitators
- **Training Sessions**: Schedule and manage training sessions with multiple facilitators
- **Training Records**: Track officer enrollments, attendance, and completion status
- **Detailed Reports**: Individual officer summaries, course statistics, and unit performance
- **Analytics**: Training trends, upcoming sessions, and completion rate analysis
- **Rate Limiting**: Configurable rate limiting to prevent abuse
- **CORS Support**: Cross-origin resource sharing for frontend integration
- **Health Monitoring**: Health check endpoints with system metrics

## Project Structure

```
police-training-api/
├── cmd/
│   └── api/                    # API application code
│       ├── main.go            # Entry point
│       ├── endpoints_test.go  # Endpoint tests
│       ├── analytics.go       # Analytics endpoints
│       ├── facilitators.go    # Facilitator endpoints
│       ├── formations.go      # Formation endpoints
│       ├── officer_training.go # Training record endpoints
│       ├── middleware.go      # Middleware functions
│       ├── context.go         # Context helpers
│       ├── errors.go          # Error handling
│       └── helpers.go         # Utility functions
│   
├── internal/
│   ├── data/                  # Data models and database logic
│   ├── mailer/                # Email functionality
│   └── validator/             # Input validation
├── migrations/                # Database migration files
├── remote/                    # Remote deployment scripts
├── vendor/                    # Go dependencies
├── go.mod                     # Go module definition
├── Makefile                   # Build automation
└── README.md                  # This file
```

## Prerequisites

- **Go**: Version 1.25 or higher
- **PostgreSQL**: Version 12 or higher
- **migrate CLI**: For database migrations
  ```bash
  # Install on macOS
  brew install golang-migrate
  ```

## Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd police-training-api
   ```

2. **Install dependencies**
   ```bash
   go mod download
   go mod vendor
   ```

3. **Create environment configuration**
   
   Create a `.envrc` file in the root directory:
   ```bash
   export POLICE_TRAINING_DB_DSN="postgres://username:password@localhost/policetraining?sslmode=disable"
   ```

4. **Source the environment file**
   ```bash
   source .envrc
   ```

## Database Setup

1. **Create the database**

Create a database named "police_training" and update the environment configurations with your username and password

2. **Run migrations**
   ```bash
   make db/migrations/up
   ```

3. **Verify database tables**
   ```bash
   make db/psql
   \dt
   ```

The migrations will create the following tables:
- users
- tokens
- permissions
- roles
- role_permissions
- regions
- postings
- ranks
- formations
- training_courses
- facilitators
- officers
- training_sessions
- session_facilitators
- officer_training

## Configuration

The application accepts the following command-line flags:

| Flag | Default | Description |
|------|---------|-------------|
| `-port` | 4000 | Server port |
| `-env` | development | Environment (development, staging, production) |
| `-db-dsn` | (required) | PostgreSQL connection string |
| `-cors-trusted-origins` | "" | Comma-separated list of trusted CORS origins |
| `-limiter-rps` | 2 | Rate limiter requests per second |
| `-limiter-burst` | 5 | Rate limiter burst size |
| `-limiter-enabled` | true | Enable/disable rate limiting |

## Running the Application

**Start the server**
```bash
make run/api
```

The server will start on `http://localhost:4000`

**Check health status**
```bash
curl http://localhost:4000/v1/healthcheck
```

## API Documentation

Base URL: `http://localhost:4000/v1`

All protected endpoints require an `Authorization: Bearer <token>` header.

### Authentication

#### Register a New User
```http
POST /v1/users
Content-Type: application/json

{
  "username": "johndoe",
  "email": "john@example.com",
  "password": "SecurePass123!",
  "role_id": 1
}
```

#### Activate User Account
```http
PUT /v1/users/activated
Content-Type: application/json

{
  "token": "ACTIVATION_TOKEN_FROM_EMAIL"
}
```

#### Authenticate and Get Token
```http
POST /v1/tokens/authentication
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "SecurePass123!"
}
```

**Response:**
```json
{
  "authentication_token": {
    "token": "YOUR_AUTH_TOKEN",
    "expiry": "2025-11-03T10:00:00Z"
  }
}
```

### Officers

#### Create an Officer
```http
POST /v1/officers
Authorization: Bearer <token>
Content-Type: application/json

{
  "registration_number": "BPD-2024-001",
  "first_name": "Michael",
  "last_name": "Johnson",
  "rank_id": 1,
  "formation_id": 1,
  "posting_id": 1,
  "email": "mjohnson@belize.police.gov",
  "phone_number": "+501-222-3344"
}
```

#### Get Officer Details
```http
GET /v1/officers/:id
Authorization: Bearer <token>
```

#### List All Officers
```http
GET /v1/officers?page=1&page_size=20
Authorization: Bearer <token>
```

#### Update an Officer
```http
PATCH /v1/officers/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "rank_id": 2,
  "posting_id": 3
}
```

#### Delete an Officer
```http
DELETE /v1/officers/:id
Authorization: Bearer <token>
```

#### Get Officer's Training History
```http
GET /v1/officers/:id/training-records
Authorization: Bearer <token>
```

### Training Courses

#### Create a Course
```http
POST /v1/courses
Authorization: Bearer <token>
Content-Type: application/json

{
  "course_name": "Community Policing Basics",
  "category": "Mandatory",
  "description": "Introduction to community-oriented policing strategies",
  "credit_hours": 28
}
```

#### Get Course Details
```http
GET /v1/courses/:id
Authorization: Bearer <token>
```

#### List All Courses
```http
GET /v1/courses?page=1&page_size=20
Authorization: Bearer <token>
```

#### Update a Course
```http
PATCH /v1/courses/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "credit_hours": 32,
  "description": "Updated description"
}
```

#### Delete a Course
```http
DELETE /v1/courses/:id
Authorization: Bearer <token>
```

### Facilitators

#### Create a Facilitator
```http
POST /v1/facilitators
Authorization: Bearer <token>
Content-Type: application/json

{
  "first_name": "Dr. Sarah",
  "last_name": "Williams",
  "rank_id": 1,
  "posting_id": 1
}
```

#### Get Facilitator Details
```http
GET /v1/facilitators/:id
Authorization: Bearer <token>
```

#### List All Facilitators
```http
GET /v1/facilitators?page=1&page_size=20
Authorization: Bearer <token>
```

#### Update a Facilitator
```http
PATCH /v1/facilitators/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "rank_id": 2
}
```

#### Delete a Facilitator
```http
DELETE /v1/facilitators/:id
Authorization: Bearer <token>
```

### Training Sessions

#### Create a Training Session
```http
POST /v1/sessions
Authorization: Bearer <token>
Content-Type: application/json

{
  "course_id": 1,
  "session_date": "2025-11-01",
  "start_time": "09:00:00",
  "end_time": "17:00:00",
  "location": "National Police Training Academy",
  "formation_id": 1,
  "facilitator_ids": [1]
}
```

#### Get Session Details
```http
GET /v1/sessions/:id
Authorization: Bearer <token>
```

#### List All Sessions
```http
GET /v1/sessions?page=1&page_size=20
Authorization: Bearer <token>
```

#### Update a Session
```http
PATCH /v1/sessions/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "location": "Updated Location"
}
```

#### Delete a Session
```http
DELETE /v1/sessions/:id
Authorization: Bearer <token>
```

#### Get Session Enrollments
```http
GET /v1/sessions/:id/enrollments?page=1&page_size=10
Authorization: Bearer <token>
```

### Officer Training Records

#### Enroll Officer in Training
```http
POST /v1/training
Authorization: Bearer <token>
Content-Type: application/json

{
  "officer_id": 1,
  "session_id": 1
}
```

#### Update Training Record
```http
PATCH /v1/training/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "attendance_status": "present",
  "completion_status": "completed",
  "date_completed": "2025-11-05"
}
```

#### Get Training Record
```http
GET /v1/training/:id
Authorization: Bearer <token>
```

#### List All Training Records
```http
GET /v1/training?page=1&page_size=20
Authorization: Bearer <token>
```

#### Delete Training Record
```http
DELETE /v1/training/:id
Authorization: Bearer <token>
```

### Reports & Analytics

#### Get Officer Training Summary
```http
GET /v1/reports/officers/:id/summary
Authorization: Bearer <token>
```

**Response:**
```json
{
  "officer_id": 1,
  "total_sessions_attended": 5,
  "total_courses_completed": 4,
  "total_credit_hours_earned": 112,
  "completion_rate": 80.0
}
```

#### Get Course Statistics
```http
GET /v1/reports/courses
Authorization: Bearer <token>
```

**Response:**
```json
{
  "courses": [
    {
      "course_id": 1,
      "course_name": "Community Policing Basics",
      "total_enrollments": 15,
      "completed_count": 12,
      "completion_rate": 80.0
    }
  ]
}
```

#### Get Training Trends
```http
GET /v1/analytics/trends?months=6
Authorization: Bearer <token>
```

**Response:**
```json
{
  "trends": [
    {
      "month": "2025-11",
      "enrollments": 25,
      "completions": 20,
      "certificates_issued": 18
    }
  ]
}
```

#### Get Upcoming Training Sessions
```http
GET /v1/analytics/upcoming-sessions?days=30
Authorization: Bearer <token>
```

**Response:**
```json
{
  "sessions": [
    {
      "session_id": 2,
      "course_name": "Community Policing Basics",
      "session_date": "2025-11-10",
      "location": "National Police Training Academy",
      "enrolled_count": 12,
      "capacity": 30
    }
  ]
}
```

### Reference Data

#### Get Regions
```http
GET /v1/regions
Authorization: Bearer <token>
```

#### Get Formations
```http
GET /v1/formations
Authorization: Bearer <token>
```

#### Get Ranks
```http
GET /v1/ranks
Authorization: Bearer <token>
```

#### Get Postings
```http
GET /v1/postings
Authorization: Bearer <token>
```

## Sample API Requests

Below is a complete workflow demonstrating the API functionality:

### 1. Start the Server
```bash
make run/api
```

### 2. Check Health Status
```bash
curl -i http://localhost:4000/v1/healthcheck
```

### 3. Register and Authenticate

**Register a user:**
```bash
curl -i -X POST http://localhost:4000/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "daban",
    "email": "dair@aban.com.bz",
    "password": "SecurePass123!",
    "role_id": 1
  }'
```

**Activate the user:**
```bash
curl -i -X PUT http://localhost:4000/v1/users/activated \
  -H "Content-Type: application/json" \
  -d '{
    "token": "ACTIVATION_TOKEN_FROM_RESPONSE"
  }'
```

**Get authentication token:**
```bash
curl -i -X POST http://localhost:4000/v1/tokens/authentication \
  -H "Content-Type: application/json" \
  -d '{
    "email": "dair@aban.com.bz",
    "password": "SecurePass123!"
  }'
```

**Save the token:**
```bash
export TOKEN="YOUR_TOKEN_HERE"
```

### 4. Get Reference Data

**Get regions:**
```bash
curl -i -H "Authorization: Bearer $TOKEN" http://localhost:4000/v1/regions
```

**Get formations:**
```bash
curl -i -H "Authorization: Bearer $TOKEN" http://localhost:4000/v1/formations
```

**Get ranks:**
```bash
curl -i -H "Authorization: Bearer $TOKEN" http://localhost:4000/v1/ranks
```

### 5. Create Resources

**Create an officer:**
```bash
curl -i -X POST http://localhost:4000/v1/officers \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "registration_number": "BPD-2024-001",
    "first_name": "Michael",
    "last_name": "Johnson",
    "rank_id": 1,
    "formation_id": 1,
    "posting_id": 1,
    "email": "mjohnson@belize.police.gov",
    "phone_number": "+501-222-3344"
  }'
```

**Get officer details:**
```bash
curl -i -H "Authorization: Bearer $TOKEN" http://localhost:4000/v1/officers/1
```

**Create a training course:**
```bash
curl -i -X POST http://localhost:4000/v1/courses \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "course_name": "Community Policing Basics",
    "category": "Mandatory",
    "description": "Introduction to community-oriented policing strategies",
    "credit_hours": 28
  }'
```

**Create a facilitator:**
```bash
curl -i -X POST http://localhost:4000/v1/facilitators \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "first_name": "Dr. Sarah",
    "last_name": "Williams",
    "rank_id": 1,
    "posting_id": 1
  }'
```

**Get facilitator details:**
```bash
curl -i -H "Authorization: Bearer $TOKEN" http://localhost:4000/v1/facilitators/1
```

### 6. Create Training Session

**Create a session with facilitators:**
```bash
curl -i -X POST http://localhost:4000/v1/sessions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "course_id": 1,
    "session_date": "2025-11-01",
    "start_time": "09:00:00",
    "end_time": "17:00:00",
    "location": "National Police Training Academy",
    "formation_id": 1,
    "facilitator_ids": [1]
  }'
```

### 7. Enroll Officer and Track Progress

**Enroll officer in training:**
```bash
curl -i -X POST http://localhost:4000/v1/training \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "officer_id": 1,
    "session_id": 1
  }'
```

**Check session enrollments:**
```bash
curl -i -H "Authorization: Bearer $TOKEN" \
  "http://localhost:4000/v1/sessions/1/enrollments?page=1&page_size=10"
```

**Update attendance status:**
```bash
curl -i -X PATCH http://localhost:4000/v1/training/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "attendance_status": "present"
  }'
```

**Update completion status:**
```bash
curl -i -X PATCH http://localhost:4000/v1/training/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "completion_status": "completed",
    "date_completed": "2025-11-05"
  }'
```

**View officer's training history:**
```bash
curl -i -H "Authorization: Bearer $TOKEN" \
  http://localhost:4000/v1/officers/1/training-records
```

### 8. Generate Reports and Analytics

**Get officer training summary:**
```bash
curl -i -H "Authorization: Bearer $TOKEN" \
  http://localhost:4000/v1/reports/officers/1/summary
```

**Get course statistics:**
```bash
curl -i -H "Authorization: Bearer $TOKEN" \
  http://localhost:4000/v1/reports/courses
```

**Get training trends (last 6 months):**
```bash
curl -i -H "Authorization: Bearer $TOKEN" \
  "http://localhost:4000/v1/analytics/trends?months=6"
```

**Get upcoming training sessions (next 30 days):**
```bash
curl -i -H "Authorization: Bearer $TOKEN" \
  "http://localhost:4000/v1/analytics/upcoming-sessions?days=30"
```

### 9. Error Handling Examples

**Unauthorized access (no token):**
```bash
curl -i -X POST http://localhost:4000/v1/officers \
  -H "Content-Type: application/json" \
  -d '{"registration_number": "TEST"}'
```

**Validation errors:**
```bash
curl -i -X POST http://localhost:4000/v1/officers \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "first_name": "",
    "email": "invalid-email"
  }'
```

**Resource not found:**
```bash
curl -i -H "Authorization: Bearer $TOKEN" \
  http://localhost:4000/v1/officers/99999
```

**Duplicate entry:**
```bash
curl -i -X POST http://localhost:4000/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "another_user",
    "email": "dair@aban.com.bz",
    "password": "SecurePass123!",
    "role_id": 1
  }'
```

## Testing

Run the test suite:
```bash
make test/api
```

The test suite includes:
- Authentication and authorization tests
- CRUD operation tests for all resources
- Validation tests
- Error handling tests
- Report and analytics tests
- 30+ test cases with comprehensive coverage

## Current Limitations

### Functionality

- **No Certificate Generation**: The system doesn't generate or store training certificates in PDF or other formats.

- **Limited Search Capabilities**: The API lacks advance search functionality for officers, courses, or sessions.

- **Basic Reporting**: Reports provide summary statistics but lack export functionality or customizable report templates.

- **No Notifications**: The system doesn't send automated email notifications for upcoming sessions, enrollment confirmations, or completion certificates.

- **Manual Activation**: User activation requires manual token entry. There's no automated email with activation links.

### Technical

- **No File Upload**: The system doesn't support uploading profile pictures for officers/facilitators or course materials/syllabi.

- **Limited Analytics**: Analytics provide basic trends and summaries but lack advanced visualizations, predictive analytics, or training gap analysis.

- **No Soft Deletes**: Deleted records are permanently removed from the database, making it impossible to recover accidentally deleted data or maintain audit trails.

- **No Audit Logging**: The system doesn't track who made changes, when changes were made, or what the previous values were.

## Future Improvements

### Core Features

**Certificate Management**
- Generate PDF certificates upon training completion
- Add endpoints to download or email certificates
- Support certificate verification with QR codes

**Advanced Search and Filtering**
- Implement full-text search
- Add filter parameters for officers by rank, formation, posting, training status
- Support complex queries

**Notification System**
- Integrate email notifications for session reminders, enrollment confirmations
- Add SMS notifications
- Support configurable notification preferences per user

**Enhanced Reporting**
- Export reports to CSV, Excel, PDF formats
- Scheduled report generation and email delivery
- Customizable report templates

### Technical Enhancements

**File Upload Support**
- Officer and facilitator profile photos
- Course materials, syllabi, and training documents
- Certificate templates for customization

**Audit and Logging**
- Complete audit trail for all data modifications
- User activity tracking and reporting

**Soft Deletes and Data Recovery**
- Implement soft deletes with `deleted_at` timestamps
- Add "trash" endpoints to view and restore deleted records
- Automatic purging of soft-deleted records after retention period

### Security Enhancements

**Enhanced Authentication**
- Two-factor authentication (2FA) 
- Password history to prevent password reuse