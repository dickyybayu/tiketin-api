# Tiketin API

Tiketin API is a REST API backend for an event management, ticketing, and attendee registration platform. It provides features for managing events, categories, ticket types, attendee registrations, authentication, role-based access control, and event discovery.

## Tech Stack

- Go
- Gin
- GORM
- PostgreSQL
- JWT
- bcrypt
- godotenv
- go-playground/validator

## Features

- Health check endpoint
- User registration and login
- Password hashing with bcrypt
- JWT authentication
- Role-based access control
- Roles: admin, organizer, attendee
- Category CRUD
- Event CRUD
- Ticket type CRUD
- Publish event endpoint
- Event registration by attendee
- Duplicate active registration prevention
- Ticket quota validation
- Ticket sold counter
- Registration cancellation
- Sold ticket decrement when registration is cancelled
- Event filtering, sorting, search, and pagination
- Public event view
- Admin event view
- Custom logging middleware
- Recovery middleware
- Request validation
- Formatted validation error response
- Consistent response format
- Layered architecture: handler, service, repository

## Project Structure

```text
tiketin-api/
├── cmd/
│   └── api/
│       └── main.go
├── config/
│   └── database.go
├── docs/
│   ├── schema.md
│   ├── permission-matrix.md
├── internal/
│   ├── dto/
│   ├── handler/
│   ├── middleware/
│   ├── model/
│   ├── repository/
│   ├── response/
│   ├── service/
│   └── utils/
├── .env
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## Prerequisites

Make sure these tools are installed:

- Go >= 1.21
- PostgreSQL >= 14
- Git
- Postman / Insomnia

## Environment Variables

Create a `.env` file in the project root:

```env
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=tiketin_db
DB_SSLMODE=disable

JWT_SECRET=super-secret-key
JWT_EXPIRES_IN_HOURS=24
```

> Do not commit the `.env` file to the repository.

## Database Setup

Login to PostgreSQL:

```bash
psql -U postgres
```

Create the database:

```sql
CREATE DATABASE tiketin_db;
```

Exit PostgreSQL:

```sql
\q
```

The application uses GORM `AutoMigrate`, so tables will be created automatically when the server starts.

## Installation

Clone the repository:

```bash
git clone https://github.com/dickyybayu/tiketin-api.git
cd tiketin-api
```

Install dependencies:

```bash
go mod tidy
```

Run the server:

```bash
go run ./cmd/api
```

The server will run at:

```text
http://localhost:8080
```

## API Response Format

### Success Response

```json
{
  "data": {},
  "message": "success message"
}
```

### Success Response with Pagination

```json
{
  "data": [],
  "meta": {
    "total_data": 10,
    "total_page": 2,
    "current_page": 1,
    "page_size": 5
  },
  "message": "success message"
}
```

### Error Response

```json
{
  "data": null,
  "message": "error message"
}
```

### Validation Error Response

```json
{
  "data": null,
  "error": [
    {
      "field": "email",
      "message": "email must be a valid email"
    }
  ],
  "message": "invalid request body"
}
```

## Authentication

Protected endpoints require this header:

```http
Authorization: Bearer <token>
```

The token is returned by the register and login endpoints.

## Roles

| Role | Description |
|---|---|
| admin | Manages all application data |
| organizer | Creates and manages their own events |
| attendee | Views events and registers for tickets |

## Endpoints

### Health Check

| Method | Endpoint | Auth | Role | Description |
|---|---|---|---|---|
| GET | `/health` | No | Public | Checks server and database status |

### Authentication

| Method | Endpoint | Auth | Role | Description |
|---|---|---|---|---|
| POST | `/api/auth/register` | No | Public | Registers a new user |
| POST | `/api/auth/login` | No | Public | Logs in and returns a JWT token |
| GET | `/api/me` | Yes | Admin, Organizer, Attendee | Retrieves authenticated user data from JWT |

### Category

| Method | Endpoint | Auth | Role | Description |
|---|---|---|---|---|
| GET | `/api/categories` | No | Public | Views all categories |
| GET | `/api/categories/:id` | No | Public | Views category details |
| POST | `/api/categories` | Yes | Admin | Creates a category |
| PUT | `/api/categories/:id` | Yes | Admin | Updates a category |
| DELETE | `/api/categories/:id` | Yes | Admin | Deletes a category |

### Event

| Method | Endpoint | Auth | Role | Description |
|---|---|---|---|---|
| GET | `/api/events` | No | Public | Views all events |
| GET | `/api/events/:id` | No | Public | Views event details |
| GET | `/api/admin/events` | Yes | Admin | Views admin event list |
| POST | `/api/events` | Yes | Admin, Organizer | Creates an event |
| PUT | `/api/events/:id` | Yes | Admin, Owner Organizer | Updates an event |
| DELETE | `/api/events/:id` | Yes | Admin, Owner Organizer | Deletes an event |
| PATCH | `/api/events/:id/publish` | Yes | Admin, Owner Organizer | Publishes an event |

### Ticket Type

| Method | Endpoint | Auth | Role | Description |
|---|---|---|---|---|
| GET | `/api/events/:id/ticket-types` | No | Public | Views ticket types for an event |
| POST | `/api/events/:id/ticket-types` | Yes | Admin, Owner Organizer | Creates a ticket type for an event |
| PUT | `/api/ticket-types/:id` | Yes | Admin, Owner Organizer | Updates a ticket type |
| DELETE | `/api/ticket-types/:id` | Yes | Admin, Owner Organizer | Deletes a ticket type |

### Registration

| Method | Endpoint | Auth | Role | Description |
|---|---|---|---|---|
| POST | `/api/events/:id/register` | Yes | Attendee | Registers for an event using a ticket type |
| GET | `/api/my-registrations` | Yes | Attendee | Views authenticated attendee's registrations |
| GET | `/api/events/:id/registrations` | Yes | Admin, Owner Organizer | Views event participants |
| PATCH | `/api/registrations/:id/cancel` | Yes | Admin, Owner Attendee | Cancels a registration |

### Test Role Routes

| Method | Endpoint | Auth | Role | Description |
|---|---|---|---|---|
| GET | `/api/organizer/dashboard` | Yes | Admin, Organizer | Test organizer access |
| GET | `/api/admin/dashboard` | Yes | Admin | Test admin access |

## Query Parameters for Events

Endpoint:

```http
GET /api/events
```

Supported query parameters:

| Query | Description | Example |
|---|---|---|
| `search` | Search by title or description | `?search=go` |
| `status` | Filter by event status | `?status=published` |
| `category_id` | Filter by category | `?category_id=2` |
| `sort` | Sort field | `?sort=start_at` |
| `order` | Sort direction: `asc` or `desc` | `?order=asc` |
| `page` | Pagination page | `?page=1` |
| `page_size` | Number of records per page | `?page_size=10` |

Example:

```http
GET /api/events?search=workshop&status=published&category_id=2&sort=start_at&order=asc&page=1&page_size=10
```

## Example Requests

### Register Admin

```http
POST /api/auth/register
Content-Type: application/json
```

```json
{
  "name": "Admin Tiketin",
  "email": "admin@tiketin.com",
  "password": "password123",
  "role": "admin"
}
```

### Register Attendee

```http
POST /api/auth/register
Content-Type: application/json
```

```json
{
  "name": "Attendee Tiketin",
  "email": "attendee@tiketin.com",
  "password": "password123",
  "role": "attendee"
}
```

### Login

```http
POST /api/auth/login
Content-Type: application/json
```

```json
{
  "email": "admin@tiketin.com",
  "password": "password123"
}
```

### Create Category

```http
POST /api/categories
Authorization: Bearer <TOKEN_ADMIN>
Content-Type: application/json
```

```json
{
  "name": "Workshop"
}
```

### Create Event

```http
POST /api/events
Authorization: Bearer <TOKEN_ADMIN_OR_ORGANIZER>
Content-Type: application/json
```

```json
{
  "title": "Go Backend Workshop",
  "description": "Workshop belajar backend menggunakan Go, Gin, dan GORM.",
  "location": "Jakarta",
  "start_at": "2026-08-10T09:00:00Z",
  "end_at": "2026-08-10T12:00:00Z",
  "category_id": 2
}
```

### Publish Event

```http
PATCH /api/events/1/publish
Authorization: Bearer <TOKEN_ADMIN_OR_ORGANIZER_OWNER>
```

### Create Ticket Type

```http
POST /api/events/1/ticket-types
Authorization: Bearer <TOKEN_ADMIN_OR_ORGANIZER_OWNER>
Content-Type: application/json
```

```json
{
  "name": "Regular",
  "description": "Regular ticket for general attendees",
  "price": 50000,
  "quota": 100,
  "sales_start": "2026-07-01T00:00:00Z",
  "sales_end": "2026-12-31T23:59:00Z"
}
```

### Register for Event

```http
POST /api/events/1/register
Authorization: Bearer <TOKEN_ATTENDEE>
Content-Type: application/json
```

```json
{
  "ticket_type_id": 1
}
```

### View My Registrations

```http
GET /api/my-registrations
Authorization: Bearer <TOKEN_ATTENDEE>
```

### View Event Registrations

```http
GET /api/events/1/registrations
Authorization: Bearer <TOKEN_ADMIN_OR_ORGANIZER_OWNER>
```

### Cancel Registration

```http
PATCH /api/registrations/1/cancel
Authorization: Bearer <TOKEN_ATTENDEE_OR_ADMIN>
```

## Business Rules

### User and Auth

- Email must be unique.
- Passwords are stored as bcrypt hashes.
- JWT stores user ID and role in its claims.
- Protected endpoints require `Authorization: Bearer <token>`.

### Category

- Category name must be unique.
- Category slug is generated automatically from category name.
- Category cannot be deleted if it still has active events.

### Event

- Event can only be created by admin or organizer.
- Organizer can only update, delete, and publish their own events.
- Admin can manage all events.
- `end_at` must be after `start_at`.
- New events start with `draft` status.
- Event can be changed to `published`.
- Event cannot be deleted if it still has ticket types.

### Ticket Type

- Ticket type belongs to one event.
- Ticket type can only be created, updated, or deleted by admin or the event owner organizer.
- `sales_end` must be after `sales_start`.
- `quota` must be greater than zero.
- `quota` cannot be updated to a value lower than `sold`.
- Ticket type cannot be deleted if it already has sold tickets.

### Registration

- Only attendees can register for an event.
- Attendees can only register for published events.
- The selected ticket type must belong to the event being registered.
- Ticket sales period must be active.
- Registration is rejected when `sold >= quota`.
- An attendee cannot have more than one active registration for the same event.
- Creating a registration increments `ticket_types.sold`.
- Cancelling a registration changes its status to `cancelled`.
- Cancelling a registration decrements `ticket_types.sold`.
- Attendees can only cancel their own registrations.
- Admin can cancel any registration.

## Documentation

- [Database Schema](docs/schema.md)
- [Permission Matrix](docs/permission-matrix.md)
