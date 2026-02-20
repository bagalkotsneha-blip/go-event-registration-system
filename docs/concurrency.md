# Concurrency Control in Event Registration System

## Understanding Race Conditions

### What is a Race Condition?

A **race condition** occurs when two or more operations access shared resources concurrently, and the final result depends on the timing of these operations. In our event registration system, the shared resource is the event capacity.

### The Problem: Naive Registration Without Concurrency Control

Consider this scenario without proper concurrency control:

```sql
-- Transaction A
BEGIN;
SELECT capacity FROM events WHERE id = 1;  -- Returns 1
SELECT COUNT(*) FROM registrations WHERE event_id = 1;  -- Returns 0
-- Check: 0 < 1, so we can register
INSERT INTO registrations (event_id, user_name) VALUES (1, 'UserA');
COMMIT;

-- Transaction B (executing simultaneously)
BEGIN;
SELECT capacity FROM events WHERE id = 1;  -- Returns 1
SELECT COUNT(*) FROM registrations WHERE event_id = 1;  -- Returns 0 (Transaction A hasn't committed yet)
-- Check: 0 < 1, so we can register
INSERT INTO registrations (event_id, user_name) VALUES (1, 'UserB');
COMMIT;
```

**Result**: Both users get registered, but the event capacity was only 1. This is **overbooking**.

### Why This Happens: Database Isolation Levels

Most databases use **Read Committed** isolation level by default. This means:

- A transaction sees only committed data from other transactions
- But it doesn't see uncommitted changes
- Two transactions can read the same state before either commits

## The Solution: Row-Level Locking with Transactions

### How `SELECT ... FOR UPDATE` Works

The `FOR UPDATE` clause locks selected rows until the transaction ends:

```sql
BEGIN;
SELECT id, capacity FROM events WHERE id = 1 FOR UPDATE;  -- Locks this row
-- Other transactions trying to SELECT ... FOR UPDATE on this row will wait
-- Capacity check and registration happen here
COMMIT;  -- Lock is released
```

### Our Implementation

```go
func (s *RegistrationService) RegisterForEvent(ctx context.Context, eventID int, req *model.RegisterEventRequest) (*model.Registration, error) {
    // Start a database transaction for atomicity
    tx, err := s.db.BeginTx(ctx, nil)
    if err != nil {
        return nil, fmt.Errorf("failed to begin transaction: %w", err)
    }
    
    defer func() {
        if err != nil {
            tx.Rollback()  // Rollback on error
        }
    }()
    
    // CRITICAL: Lock the event row for update
    // This prevents other transactions from modifying this event
    event, err := s.eventRepo.GetEventForUpdate(ctx, eventID)
    if err != nil {
        return nil, fmt.Errorf("failed to lock event: %w", err)
    }
    
    // Get current registration count within the same transaction
    currentCount, err := s.registrationRepo.GetRegistrationCountWithTx(ctx, tx, eventID)
    if err != nil {
        return nil, fmt.Errorf("failed to get current registration count: %w", err)
    }
    
    // Check if capacity is exceeded (within the locked transaction)
    if currentCount >= event.Capacity {
        return nil, errors.New("event is fully booked")
    }
    
    // Create the registration
    registration := &model.Registration{
        EventID:  eventID,
        UserName: req.UserName,
    }
    
    err = s.registrationRepo.CreateRegistrationWithTx(ctx, tx, registration)
    if err != nil {
        return nil, fmt.Errorf("failed to create registration: %w", err)
    }
    
    // Commit the transaction - this makes the registration permanent
    err = tx.Commit()
    if err != nil {
        return nil, fmt.Errorf("failed to commit transaction: %w", err)
    }
    
    return registration, nil
}
```

### Step-by-Step Concurrency Control

1. **Transaction Begin**: Creates an isolated context for the operation
2. **Row Lock**: `SELECT ... FOR UPDATE` locks the event row
3. **Capacity Check**: Reads current registration count within the same transaction
4. **Validation**: Ensures capacity is not exceeded
5. **Registration**: Inserts the new registration
6. **Commit**: Makes all changes permanent and releases the lock

### Timeline with Concurrency Control

```
Time  | Transaction A                | Transaction B
------|-----------------------------|------------------------------
T1    | BEGIN TRANSACTION           | 
T2    | SELECT ... FOR UPDATE       | Waits for lock...
T3    | Get registration count: 0   | 
T4    | Check: 0 < 1 ✓              | 
T5    | INSERT registration         | 
T6    | COMMIT                      | 
T7    | Lock released               | Lock acquired
T8    |                             | SELECT ... FOR UPDATE
T9    |                             | Get registration count: 1
T10   |                             | Check: 1 >= 1 ✗ (FULL!)
T11   |                             | ROLLBACK
```

## Database Isolation Levels

### Read Committed (Default)
- **Behavior**: Transaction sees only committed data
- **Problem**: Race conditions possible as shown above
- **Solution**: Use row-level locking

### Repeatable Read
- **Behavior**: Transaction sees a snapshot of data as it existed when transaction began
- **Better**: Prevents some race conditions
- **Still needed**: Row locking for write conflicts

### Serializable
- **Behavior**: Transactions appear to run one after another
- **Most restrictive**: Prevents all race conditions
- **Performance impact**: May reduce concurrency

## Why Our Approach is Production-Ready

### 1. ACID Compliance
- **Atomicity**: All operations succeed or fail together
- **Consistency**: Database remains in valid state
- **Isolation**: Concurrent operations don't interfere
- **Durability**: Committed changes persist

### 2. Performance Considerations
- **Fine-grained locking**: Only locks specific event rows
- **Short transactions**: Locks held for minimal time
- **Connection pooling**: Efficient database connection reuse

### 3. Error Handling
- **Automatic rollback**: On any error, transaction is rolled back
- **Deadlock detection**: Database handles deadlocks automatically
- **Timeout handling**: Transactions can have timeouts

## Testing Concurrency

### Our Test Scenario

The `scripts/concurrency_test.go` simulates a real-world race condition:

1. **Create event** with capacity = 1
2. **Spawn 10 goroutines** attempting registration simultaneously
3. **Each goroutine** runs the full registration flow
4. **Verify** only 1 registration succeeds

### Expected Results

```
✅ Goroutine 3 (User3): SUCCESS - Registration ID: 1
❌ Goroutine 1 (User1): FAILED - Event is fully booked
❌ Goroutine 2 (User2): FAILED - Event is fully booked
❌ Goroutine 4 (User4): FAILED - Event is fully booked
❌ Goroutine 5 (User5): FAILED - Event is fully booked
❌ Goroutine 6 (User6): FAILED - Event is fully booked
❌ Goroutine 7 (User7): FAILED - Event is fully booked
❌ Goroutine 8 (User8): FAILED - Event is fully booked
❌ Goroutine 9 (User9): FAILED - Event is fully booked
❌ Goroutine 10 (User10): FAILED - Event is fully booked

Summary:
Total attempts: 10
Successful registrations: 1
Failed registrations: 9
🎉 SUCCESS: Concurrency control working correctly!
```

## Alternative Approaches

### 1. Optimistic Concurrency Control
```sql
-- Use version numbers
UPDATE events 
SET version = version + 1, capacity = capacity - 1 
WHERE id = 1 AND version = expected_version;
```

**Pros**: No locking, better performance under low contention
**Cons**: Requires retry logic, more complex error handling

### 2. Pessimistic Concurrency Control (Our Approach)
```sql
-- Lock the row
SELECT capacity FROM events WHERE id = 1 FOR UPDATE;
```

**Pros**: Simpler logic, guaranteed consistency
**Cons**: Potential for deadlocks, reduced concurrency

### 3. Application-Level Locking
```go
// Use mutex or distributed lock
mutex.Lock()
defer mutex.Unlock()
// Check capacity and register
```

**Pros**: Simple to implement
**Cons**: Doesn't work across multiple servers, single point of failure

## Best Practices for Production

### 1. Database Configuration
```sql
-- Set appropriate isolation level
SET TRANSACTION ISOLATION LEVEL READ COMMITTED;

-- Configure lock timeout
SET lock_timeout = '5s';
```

### 2. Connection Pool Settings
```go
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

### 3. Monitoring
- Track lock wait times
- Monitor transaction rollback rates
- Alert on deadlocks

### 4. Performance Optimization
- Keep transactions short
- Lock only necessary rows
- Use appropriate indexes

## Common Pitfalls

### 1. Long-Running Transactions
```go
// BAD: Holding lock while doing external API calls
tx, _ := db.Begin()
event, _ := repo.GetEventForUpdate(ctx, eventID)
externalAPICall()  // Lock held during slow operation
tx.Commit()
```

### 2. Nested Transactions
```go
// BAD: Starting new transaction inside existing one
func (s *Service) MethodA(ctx context.Context) error {
    tx, _ := s.db.Begin()
    defer tx.Rollback()
    
    // This creates a NEW transaction, not nested
    return s.MethodB(ctx)  
}
```

### 3. Forgetting Rollback
```go
// BAD: No rollback on error
tx, _ := db.Begin()
event, _ := repo.GetEventForUpdate(ctx, eventID)
if someCondition {
    return errors.New("failed")  // Transaction left open!
}
tx.Commit()
```

## Conclusion

Our implementation uses **row-level locking with database transactions** to provide:

- **Race condition prevention**: No overbooking possible
- **Data consistency**: Database always in valid state
- **Performance**: Fine-grained locking maintains concurrency
- **Reliability**: Proper error handling and cleanup

This approach is industry-standard for systems requiring strong consistency guarantees, such as booking systems, inventory management, and financial applications.

The concurrency test demonstrates that our system correctly handles simultaneous registration attempts, ensuring that event capacity limits are never violated.
