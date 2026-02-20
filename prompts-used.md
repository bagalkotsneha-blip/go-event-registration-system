# Prompts Used in Event Registration & Ticketing System Development

## Initial Project Request

The following prompt was used to generate the complete Event Registration & Ticketing System:

```
Generate a complete production-ready Go (Golang) REST API project for the following capstone problem.

Project Title:
Event Registration & Ticketing System API

Language Requirement:
Strictly use Go (Golang). Do not use any other programming language.

Database:
PostgreSQL using database/sql package.

Architecture:
Use clean layered architecture with the following structure:

event-ticketing/
├── cmd/main.go
├── internal/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   ├── model/
├── migrations/
├── scripts/
├── README.md
├── docs/concurrency.md
├── prompts-used.md

Functional Requirements:

1. POST /events
   - Create event (name, description, capacity)

2. GET /events
   - List events

3. POST /events/{id}/register
   - Register a user for event
   - Must prevent overbooking

4. GET /events/{id}/registrations
   - List registrations

Critical Concurrency Requirement:

The registration logic MUST:
- Start a database transaction
- Use SELECT ... FOR UPDATE to lock event row
- Check capacity inside transaction
- If capacity exceeded → rollback
- If available → insert registration
- Commit transaction

Explain in comments how this prevents race conditions.

Database Schema:

events table:
- id (primary key)
- name
- description
- capacity
- created_at

registrations table:
- id (primary key)
- event_id (foreign key referencing events.id)
- user_name
- registered_at

Include:
- Proper foreign key constraints
- NOT NULL constraints
- Index on event_id
- SQL migration file

Concurrent Simulation Requirement:

Add a Go script inside scripts/ that:
- Creates an event with capacity = 1
- Spawns 10 goroutines using sync.WaitGroup
- Each goroutine attempts to register
- Print success/failure
- Demonstrate only 1 succeeds

Documentation Requirements:

Generate:
1. README.md including:
   - Project overview
   - Setup steps
   - API documentation
   - Concurrency explanation
   - How to run simulation

2. docs/concurrency.md explaining:
   - What is race condition
   - Why naive approach fails
   - How transaction with row-level locking prevents overbooking
   - Brief mention of isolation levels

Code Quality Requirements:

- Proper error handling
- Use context in DB operations
- Return correct HTTP status codes
- Modular and clean code
- No single-file implementation
- Production-style structure

Ensure all capstone deliverables are fulfilled.
```

## Key Requirements Extracted

### Technical Stack
- **Language**: Go (Golang) only
- **Database**: PostgreSQL with database/sql package
- **Architecture**: Clean layered architecture
- **Concurrency**: Row-level locking with transactions

### Critical Features
1. **Event Management**: CRUD operations for events
2. **Registration System**: User registration with concurrency control
3. **Race Condition Prevention**: SELECT FOR UPDATE with transactions
4. **Concurrency Testing**: Automated simulation with goroutines

### Architecture Requirements
- **cmd/main.go**: Application entry point
- **internal/handler/**: HTTP request handlers
- **internal/service/**: Business logic layer
- **internal/repository/**: Database operations
- **internal/model/**: Data models and types
- **migrations/**: Database schema files
- **scripts/**: Utility scripts including concurrency test
- **docs/**: Documentation including concurrency explanation

### Concurrency Implementation
The registration logic must implement:
1. Database transaction start
2. Row-level locking with SELECT FOR UPDATE
3. Capacity check within transaction
4. Conditional rollback/commit
5. Detailed comments explaining race condition prevention

### Testing Requirements
- Create event with capacity = 1
- Spawn 10 concurrent goroutines
- Each attempts registration
- Demonstrate only 1 succeeds
- Use sync.WaitGroup for coordination

### Documentation Requirements
1. **README.md**: Complete project documentation
2. **docs/concurrency.md**: Detailed concurrency explanation
3. **prompts-used.md**: This file documenting the development process

## Development Approach

The project was developed following these principles:

1. **Incremental Development**: Built layer by layer from models to handlers
2. **Concurrency First**: Implemented proper transaction handling from the start
3. **Production Ready**: Included error handling, logging, and graceful shutdown
4. **Clean Architecture**: Maintained separation of concerns across layers
5. **Comprehensive Testing**: Created automated concurrency simulation

## Implementation Highlights

### Database Schema
- Events table with capacity constraints
- Registrations table with foreign key relationships
- Proper indexing for performance
- NOT NULL constraints for data integrity

### Concurrency Control
- Row-level locking with SELECT FOR UPDATE
- Transaction-based registration flow
- Proper rollback on errors
- Detailed comments explaining the mechanism

### API Design
- RESTful endpoints with proper HTTP methods
- Consistent JSON response format
- Appropriate HTTP status codes
- Error handling with meaningful messages

### Production Features
- Graceful server shutdown
- Health check endpoint
- Environment variable configuration
- Structured logging

This prompt-driven approach ensured all requirements were systematically addressed while maintaining code quality and architectural best practices.
