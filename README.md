# Event Registration & Ticketing System API

A production-ready Go REST API for event registration and ticketing with proper concurrency control to prevent overbooking.

## Features

- **Event Management**: Create and list events with capacity limits
- **Registration System**: User registration with concurrency-safe overbooking prevention
- **Database Transactions**: ACID-compliant operations with row-level locking
- **Clean Architecture**: Layered architecture with separation of concerns
- **Production Ready**: Proper error handling, logging, and graceful shutdown

## Architecture

```
event-ticketing/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── handler/             # HTTP handlers
│   ├── service/             # Business logic layer
│   ├── repository/          # Database operations
│   └── model/               # Data models and types
├── migrations/              # Database migration files
├── scripts/                 # Utility scripts
├── docs/                    # Documentation
├── go.mod                   # Go module file
└── README.md               # This file
```

## Technology Stack

- **Language**: Go 1.21+
- **Database**: PostgreSQL
- **HTTP Router**: Standard library `net/http`
- **Database Driver**: `github.com/lib/pq`

## Database Schema

### Events Table
```sql
CREATE TABLE events (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    capacity INTEGER NOT NULL CHECK (capacity >= 0),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

### Registrations Table
```sql
CREATE TABLE registrations (
    id SERIAL PRIMARY KEY,
    event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    user_name VARCHAR(255) NOT NULL,
    registered_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unique_event_user UNIQUE (event_id, user_name)
);
```

## API Endpoints

### Events

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/events` | Create a new event |
| GET | `/events` | List all events with registration counts |
| GET | `/events/{id}` | Get specific event details |

### Registrations

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/events/{id}/register` | Register a user for an event |
| GET | `/events/{id}/registrations` | List all registrations for an event |

### Health Check

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Check API health status |

## Request/Response Formats

### Create Event
```json
POST /events
{
  "name": "Tech Conference 2024",
  "description": "Annual technology conference",
  "capacity": 100
}
```

### Register for Event
```json
POST /events/1/register
{
  "user_name": "John Doe"
}
```

### Standard Response Format
```json
{
  "success": true,
  "message": "Event created successfully",
  "data": {
    "id": 1,
    "name": "Tech Conference 2024",
    "description": "Annual technology conference",
    "capacity": 100,
    "created_at": "2024-01-01T10:00:00Z"
  }
}
```

## Setup Instructions

### Prerequisites

1. **Go 1.21+**: [Install Go](https://golang.org/doc/install)
2. **PostgreSQL**: [Install PostgreSQL](https://www.postgresql.org/download/)
3. **Git**: For version control

### Installation

1. **Clone the repository** (if using version control):
   ```bash
   git clone <repository-url>
   cd event-ticketing
   ```

2. **Install dependencies**:
   ```bash
   go mod download
   ```

3. **Set up PostgreSQL database**:
   ```sql
   CREATE DATABASE eventticketing;
   CREATE USER postgres WITH PASSWORD 'password';
   GRANT ALL PRIVILEGES ON DATABASE eventticketing TO postgres;
   ```

4. **Run database migrations**:
   ```bash
   psql -h localhost -U postgres -d eventticketing -f migrations/001_initial_schema.sql
   ```

5. **Set environment variables** (optional):
   ```bash
   export DATABASE_URL="postgres://postgres:password@localhost/eventticketing?sslmode=disable"
   export PORT="8080"
   ```

### Running the Application

1. **Start the API server**:
   ```bash
   go run cmd/main.go
   ```

2. **Server will start on**: `http://localhost:8080`

3. **Verify health**:
   ```bash
   curl http://localhost:8080/health
   ```

## Concurrency Control

This system implements **row-level locking** to prevent race conditions during event registration:

### How It Works

1. **Database Transaction**: Each registration operation runs within a transaction
2. **Row Locking**: Uses `SELECT ... FOR UPDATE` to lock the event row
3. **Capacity Check**: Verifies available capacity within the locked transaction
4. **Atomic Operation**: Registration insert happens only if capacity is available
5. **Transaction Commit**: Changes are committed only if all steps succeed

### Why This Prevents Race Conditions

- **Mutual Exclusion**: Only one transaction can modify the event row at a time
- **Isolation**: Other concurrent registrations wait for the lock to be released
- **Consistency**: Capacity check and registration insert happen atomically
- **Durability**: Committed transactions persist even in system failures

### Example Scenario

Without proper locking:
```
Time  | Transaction A                | Transaction B
------|-----------------------------|------------------------------
T1    | Read capacity: 1            | 
T2    |                             | Read capacity: 1
T3    | Check: 0 < 1 ✓              | 
T4    |                             | Check: 0 < 1 ✓
T5    | Insert registration         | 
T6    |                             | Insert registration (OVERBOOK!)
```

With row-level locking:
```
Time  | Transaction A                | Transaction B
------|-----------------------------|------------------------------
T1    | Lock event row              | 
T2    | Read capacity: 1            | Wait for lock...
T3    | Check: 0 < 1 ✓              | 
T4    | Insert registration         | 
T5    | Commit & release lock       | 
T6    |                             | Lock acquired, read capacity: 1
T7    |                             | Read current count: 1
T8    |                             | Check: 1 >= 1 ✗ (FULL!)
T9    |                             | Rollback
```

## Testing Concurrency

### Manual Testing

1. **Create an event with capacity 1**:
   ```bash
   curl -X POST http://localhost:8080/events \
     -H "Content-Type: application/json" \
     -d '{"name":"Test Event","capacity":1}'
   ```

2. **Simulate concurrent registrations**:
   ```bash
   # Run these commands simultaneously in different terminals
   curl -X POST http://localhost:8080/events/1/register \
     -H "Content-Type: application/json" \
     -d '{"user_name":"User1"}'
   
   curl -X POST http://localhost:8080/events/1/register \
     -H "Content-Type: application/json" \
     -d '{"user_name":"User2"}'
   ```

### Automated Concurrency Test

Run the built-in concurrency simulation:

```bash
cd scripts
go run concurrency_test.go
```

This script:
- Creates an event with capacity = 1
- Spawns 10 goroutines attempting registration simultaneously
- Demonstrates that only 1 registration succeeds
- Shows the effectiveness of row-level locking

## API Usage Examples

### Create an Event
```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Go Workshop",
    "description": "Learn Go programming",
    "capacity": 50
  }'
```

### List All Events
```bash
curl http://localhost:8080/events
```

### Register for an Event
```bash
curl -X POST http://localhost:8080/events/1/register \
  -H "Content-Type: application/json" \
  -d '{"user_name":"Alice Johnson"}'
```

### View Event Registrations
```bash
curl http://localhost:8080/events/1/registrations
```

## Error Handling

The API returns appropriate HTTP status codes:

- `200 OK`: Successful request
- `201 Created`: Resource created successfully
- `400 Bad Request`: Invalid request data
- `404 Not Found`: Resource not found
- `409 Conflict`: Resource conflict (event fully booked, user already registered)
- `500 Internal Server Error`: Server error

Error response format:
```json
{
  "success": false,
  "error": "Event is fully booked"
}
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_URL` | `postgres://postgres:password@localhost/eventticketing?sslmode=disable` | PostgreSQL connection string |
| `PORT` | `8080` | Server port |

## Development

### Project Structure

- **cmd/main.go**: Application entry point and server setup
- **internal/handler/**: HTTP request handlers
- **internal/service/**: Business logic and use cases
- **internal/repository/**: Database operations and queries
- **internal/model/**: Data structures and types
- **migrations/**: Database schema migrations
- **scripts/**: Utility and testing scripts

### Adding New Features

1. **Model**: Define data structures in `internal/model/`
2. **Repository**: Implement database operations in `internal/repository/`
3. **Service**: Add business logic in `internal/service/`
4. **Handler**: Create HTTP handlers in `internal/handler/`
5. **Routes**: Wire up handlers in `cmd/main.go`

### Database Migrations

Create new migration files in the `migrations/` directory with descriptive names:
```
migrations/002_add_indexes.sql
migrations/003_add_user_table.sql
```

## Production Considerations

### Security

- **Input Validation**: Validate all user inputs
- **SQL Injection Prevention**: Use parameterized queries
- **Rate Limiting**: Implement rate limiting for API endpoints
- **Authentication**: Add JWT or OAuth2 authentication

### Performance

- **Connection Pooling**: Configure database connection pool
- **Indexing**: Add database indexes for frequently queried columns
- **Caching**: Implement Redis caching for frequently accessed data
- **Monitoring**: Add metrics and logging

### Scalability

- **Load Balancing**: Deploy behind a load balancer
- **Database Replication**: Use read replicas for scaling reads
- **Microservices**: Consider splitting into microservices for larger scale

## Troubleshooting

### Common Issues

1. **Database Connection Failed**:
   - Check PostgreSQL is running
   - Verify connection string in `DATABASE_URL`
   - Ensure database exists

2. **Migration Errors**:
   - Run migrations with correct database user
   - Check SQL syntax in migration files

3. **Port Already in Use**:
   - Change `PORT` environment variable
   - Kill process using the port: `lsof -ti:8080 | xargs kill`

### Logs

The application logs to stdout. For production, consider:
- Structured logging with log levels
- Log aggregation with ELK stack
- Error tracking with Sentry

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.

## Support

For issues and questions:
- Create an issue in the repository
- Check the troubleshooting section
- Review the concurrency documentation in `docs/concurrency.md`
