# Tiketin API — Permission Matrix

This documentation explains role-based access control in the Tiketin API.

## 1. Roles

| Role | Description |
| --- | --- |
| admin | Manages all application data |
| organizer | Creates and manages their own events |
| attendee | Views events and registers for tickets |

## 2. Authentication Endpoints

| Method | Endpoint | Public | Admin | Organizer | Attendee | Description |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| POST | `/api/auth/register` | Yes | Yes | Yes | Yes | Registers a new user |
| POST | `/api/auth/login` | Yes | Yes | Yes | Yes | Logs in and receives a JWT token |
| GET | `/api/me` | No | Yes | Yes | Yes | Retrieves user data from the JWT token |
| GET | `/api/organizer/dashboard` | No | Yes | Yes | No | Test endpoint for organizers and admins |
| GET | `/api/admin/dashboard` | No | Yes | No | No | Test endpoint for admins |

## 3. Implemented Endpoint Permissions

### Categories

| Method | Endpoint | Public | Admin | Organizer | Attendee | Description |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| GET | `/api/categories` | Yes | Yes | Yes | Yes | Views the list of categories |
| GET | `/api/categories/:id` | Yes | Yes | Yes | Yes | Views category details |
| POST | `/api/categories` | No | Yes | No | No | Creates a category |
| PUT | `/api/categories/:id` | No | Yes | No | No | Updates a category |
| DELETE | `/api/categories/:id` | No | Yes | No | No | Deletes a category |

### Events

| Method | Endpoint | Public | Admin | Organizer | Attendee | Description |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| GET | `/api/events` | Yes | Yes | Yes | Yes | Views the list of events |
| GET | `/api/events/:id` | Yes | Yes | Yes | Yes | Views event details |
| GET | `/api/admin/events` | No | Yes | No | No | Views admin event list |
| POST | `/api/events` | No | Yes | Yes | No | Creates an event |
| PUT | `/api/events/:id` | No | Yes | Owner only | No | Updates an event |
| DELETE | `/api/events/:id` | No | Yes | Owner only | No | Deletes an event |
| PATCH | `/api/events/:id/publish` | No | Yes | Owner only | No | Publishes an event |

### Ticket Types

| Method | Endpoint | Public | Admin | Organizer | Attendee | Description |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| GET | `/api/events/:id/ticket-types` | Yes | Yes | Yes | Yes | Views the ticket types for an event |
| POST | `/api/events/:id/ticket-types` | No | Yes | Owner only | No | Creates a ticket type for an event |
| PUT | `/api/ticket-types/:id` | No | Yes | Owner only | No | Updates a ticket type |
| DELETE | `/api/ticket-types/:id` | No | Yes | Owner only | No | Deletes a ticket type |

### Registrations

| Method | Endpoint | Public | Admin | Organizer | Attendee | Description |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| POST | `/api/events/:id/register` | No | No | No | Yes | Registers an attendee for an event |
| GET | `/api/my-registrations` | No | No | No | Yes | Allows an attendee to view their own registrations |
| GET | `/api/events/:id/registrations` | No | Yes | Owner only | No | Allows an admin or event owner to view event participants |
| PATCH | `/api/registrations/:id/cancel` | No | Yes | No | Owner only | Cancels a registration |

## 4. RBAC Rules

- Public endpoints do not require a JWT token.
- Protected endpoints must include the `Authorization: Bearer <token>` header.
- Admins have full access to administrative resources.
- Organizers may only manage events they own.
- Organizers may only manage ticket types for events they own.
- Attendees may only register for events and manage their own registrations.
- Update and delete endpoints must implement ownership checks.
- Roles with limited access must not be able to call endpoints outside their permissions.
- Registration is only allowed for attendees.
- Admins can view event registrations and cancel any registration.
- Attendees can only cancel their own registration.

## 5. Business Access Rules

### Event Rules

- Admin can create, update, delete, and publish any event.
- Organizer can create events.
- Organizer can only update, delete, and publish their own events.
- Attendee cannot create, update, delete, or publish events.

### Ticket Type Rules

- Public users can view ticket types for an event.
- Admin can create, update, and delete any ticket type.
- Organizer can only create, update, and delete ticket types for their own events.
- Attendee cannot create, update, or delete ticket types.

### Registration Rules

- Only attendees can register for an event.
- Attendees can only register for published events.
- Attendees cannot register twice for the same event while they already have an active registration.
- Registration is rejected when ticket quota is sold out.
- Creating a registration increments the ticket type `sold` value.
- Cancelling a registration changes its status to `cancelled`.
- Cancelling a registration decrements the ticket type `sold` value.

