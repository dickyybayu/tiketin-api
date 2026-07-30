\\# Tiketin API — Database Schema

This documentation explains the database design for the Tiketin API mini project, a REST API backend for an event management, ticketing, and ticket registration platform.

## 1. Entity Relationship Overview

```text
User
 ├── has many Events as Organizer
 └── has many Registrations

Category
 └── has many Events

Event
 ├── belongs to User as Organizer
 ├── belongs to Category
 ├── has many TicketTypes
 └── has many Registrations

TicketType
 ├── belongs to Event
 └── has many Registrations

Registration
 ├── belongs to User
 ├── belongs to Event
 └── belongs to TicketType
```

## 2. Entities

### users

Stores application user data, including organisers, attendees, and administrators.

| Field | Type | Description |
| --- | --- | --- |
| id | uint | Primary key |
| name | string | User's name |
| email | string | Unique user email address |
| password_hash | string | Hashed password |
| role | string enum | User role: admin, organizer, attendee |
| created_at | timestamp | Time when the record was created |
| updated_at | timestamp | Time when the record was last updated |
| deleted_at | timestamp nullable | Soft delete marker |

Relationships:

- Has many `events` as organizer
- Has many `registrations`

### categories

Stores event categories, such as seminars, workshops, concerts, or festivals.

| Field | Type | Description |
| --- | --- | --- |
| id | uint | Primary key |
| name | string | Category name |
| slug | string | Unique slug generated from the name |
| created_at | timestamp | Time when the record was created |
| updated_at | timestamp | Time when the record was last updated |
| deleted_at | timestamp nullable | Soft delete marker |

Relationships:

- Has many `events`

### events

Stores event data created by organisers.

| Field | Type | Description |
| --- | --- | --- |
| id | uint | Primary key |
| title | string | Event title |
| slug | string | Unique slug generated from the title |
| description | text | Event description |
| location | string | Event location |
| start_at | timestamp | Event start time |
| end_at | timestamp | Event end time |
| status | string enum | Event status: draft, published, cancelled, completed |
| organizer_id | uint | Foreign key referencing users.id |
| category_id | uint | Foreign key referencing categories.id |
| created_at | timestamp | Time when the record was created |
| updated_at | timestamp | Time when the record was last updated |
| deleted_at | timestamp nullable | Soft delete marker |

Relationships:

- Belongs to `users` as organizer
- Belongs to `categories`
- Has many `ticket_types`
- Has many `registrations`

### ticket_types

Stores ticket types for each event.

| Field | Type | Description |
| --- | --- | --- |
| id | uint | Primary key |
| event_id | uint | Foreign key referencing events.id |
| name | string | Ticket type name, such as Regular or VIP |
| description | string | Short ticket description |
| price | int64 | Ticket price in Indonesian Rupiah |
| quota | int | Maximum number of available tickets |
| sold | int | Number of tickets already sold |
| sales_start | timestamp | Ticket sales start time |
| sales_end | timestamp | Ticket sales end time |
| created_at | timestamp | Time when the record was created |
| updated_at | timestamp | Time when the record was last updated |
| deleted_at | timestamp nullable | Soft delete marker |

Relationships:

- Belongs to `events`
- Has many `registrations`

### registrations

Stores attendee registration data for a specific event and selected ticket type.

| Field | Type | Description |
| --- | --- | --- |
| id | uint | Primary key |
| user_id | uint | Foreign key referencing users.id |
| event_id | uint | Foreign key referencing events.id |
| ticket_type_id | uint | Foreign key referencing ticket_types.id |
| status | string enum | Registration status: active, cancelled |
| created_at | timestamp | Time when the record was created |
| updated_at | timestamp | Time when the record was last updated |
| deleted_at | timestamp nullable | Soft delete marker |

Relationships:

- Belongs to `users`
- Belongs to `events`
- Belongs to `ticket_types`

## 3. Enums

### UserRole

```go
type UserRole string

const (
	UserRoleAdmin     UserRole = "admin"
	UserRoleOrganizer UserRole = "organizer"
	UserRoleAttendee  UserRole = "attendee"
)
```

### EventStatus

```go
type EventStatus string

const (
	EventStatusDraft     EventStatus = "draft"
	EventStatusPublished EventStatus = "published"
	EventStatusCancelled EventStatus = "cancelled"
	EventStatusCompleted EventStatus = "completed"
)
```

### RegistrationStatus

```go
type RegistrationStatus string

const (
	RegistrationStatusActive    RegistrationStatus = "active"
	RegistrationStatusCancelled RegistrationStatus = "cancelled"
)
```

## 4. GORM Hooks

### Category BeforeCreate

When a category is created, the `slug` field is automatically generated from the `name` field.

Example:

```text
Name: Music Festival
Slug: music-festival
```

### Event BeforeCreate

When an event is created, the `slug` field is automatically generated from the `title` field.

Example:

```text
Title: Go Backend Workshop
Slug: go-backend-workshop
```

### Category BeforeDelete

A category cannot be deleted if it still has active events.

Reasons:

- Prevents events from losing their category
- Maintains data integrity
- Prevents orphan records

### Event BeforeDelete

An event cannot be deleted if it still has ticket types.

Reasons:

- Prevents ticket data from having an unclear relationship
- Maintains consistency between events and tickets
- Provides safer behaviour for a ticketing system

## 5. Business Rules Related to Schema

### Event

- A new event starts with `draft` status.
- An event can be published using the publish endpoint.
- Only admin or the organizer who owns the event can update, delete, or publish an event.
- `end_at` must be after `start_at`.

### TicketType

- A ticket type belongs to one event.
- `quota` represents the maximum available tickets.
- `sold` represents the number of currently sold or active tickets.
- `sales_end` must be after `sales_start`.
- A ticket type cannot be deleted if it already has sold tickets.
- `quota` cannot be updated to a value lower than `sold`.

### Registration

- Only attendees can register for an event.
- Attendees can only register for published events.
- The selected ticket type must belong to the event being registered.
- Ticket sales must be active based on `sales_start` and `sales_end`.
- Registration is rejected if `sold >= quota`.
- An attendee cannot have more than one active registration for the same event.
- Creating a registration increments `ticket_types.sold`.
- Cancelling a registration changes its status to `cancelled`.
- Cancelling a registration decrements `ticket_types.sold`.

## 6. Design Decisions

### Using Soft Deletes

The main models use `gorm.DeletedAt` so that records are not permanently removed from the database immediately. This is important for auditing, data recovery, and transaction history.

### Using Slugs

Slugs are used so that resources can be accessed through more readable URLs, for example:

```text
/events/go-backend-workshop
/categories/music-festival
```

### Using an Integer for Price

The `price` field uses `int64` instead of `float64` to avoid decimal precision issues when storing monetary values.

Examples:

```text
50000 = Rp50,000
150000 = Rp150,000
```

### Separating Event and TicketType

A single event can have multiple ticket types, such as:

- Regular
- VIP
- Early Bird
- Student Pass

Therefore, ticket types are stored as a separate entity.

### Separating Registration from TicketType

Registration is stored as a separate entity because one user can register for an event using a specific ticket type. This separation makes it easier to track attendees, selected ticket types, registration status, and cancellation history.

### Using Transactions for Registration

Creating and cancelling registrations update more than one table:

- `registrations`
- `ticket_types`

Because of that, registration creation and cancellation should be handled inside a database transaction to keep ticket quota data consistent.
