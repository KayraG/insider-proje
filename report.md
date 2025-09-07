# Insider Project - Financial Transaction System

## 📋 Project Purpose

The Insider Project is a comprehensive **Go-based financial transaction system** designed to handle high-volume financial operations with enterprise-grade features. The system provides:

- **Secure User Management**: Registration, authentication, and role-based authorization
- **Financial Transactions**: Credit, debit, and transfer operations with real-time processing
- **Balance Management**: Thread-safe balance tracking and historical data
- **Concurrent Processing**: High-performance transaction processing using worker pools
- **Audit Trail**: Complete audit logging for compliance and security
- **Monitoring & Observability**: Real-time metrics, logging, and health monitoring
- **Production Ready**: Docker containerization, security features, and scalability

## 🏗️ Project Structure

```
insider-project/
├── cmd/                           # Application entry points
├── internal/                      # Private application code
│   ├── config/                   # Configuration management
│   │   └── config.go            # Environment-based configuration
│   ├── database/                 # Database setup and migrations
│   │   ├── database.go          # Database connection and setup
│   │   └── migrations.go        # Database schema definitions
│   ├── handlers/                 # HTTP request handlers
│   │   ├── auth_handler.go      # Authentication endpoints
│   │   ├── user_handler.go      # User management endpoints
│   │   ├── transaction_handler.go # Transaction endpoints
│   │   └── balance_handler.go   # Balance endpoints
│   ├── middleware/               # HTTP middleware
│   │   ├── middleware.go        # Core middleware (auth, CORS, rate limiting)
│   │   └── metrics.go           # Prometheus metrics collection
│   ├── models/                   # Domain models and data structures
│   │   ├── user.go              # User model with validation
│   │   ├── transaction.go       # Transaction model with state management
│   │   ├── balance.go           # Thread-safe balance model
│   │   └── audit_log.go         # Audit logging model
│   ├── repository/               # Data access layer
│   │   ├── interfaces.go        # Repository interfaces
│   │   ├── user_repository.go   # User data operations
│   │   ├── transaction_repository.go # Transaction data operations
│   │   ├── balance_repository.go # Balance data operations
│   │   └── audit_log_repository.go # Audit log operations
│   ├── server/                   # HTTP server setup
│   │   └── server.go            # Server configuration and routing
│   ├── services/                 # Business logic layer
│   │   ├── user_service.go      # User business logic
│   │   ├── transaction_service.go # Transaction processing
│   │   ├── balance_service.go   # Balance management
│   │   └── user_service_test.go # Unit tests
│   └── worker/                   # Concurrent processing
│       ├── worker_pool.go       # Worker pool implementation
│       ├── transaction_processor.go # Transaction job processing
│       └── errors.go            # Worker-specific errors
├── pkg/                          # Public library code
│   └── logger/                   # Logging utilities
│       └── logger.go            # Structured logging setup
├── monitoring/                   # Monitoring configuration
│   ├── prometheus.yml           # Prometheus configuration
│   └── grafana/                 # Grafana dashboards and datasources
├── scripts/                      # Database scripts
│   └── init-db.sql              # Database initialization
├── docker-compose.yml           # Multi-service Docker setup
├── Dockerfile                   # Application containerization
├── redis.conf                   # Redis security configuration
├── Makefile                     # Build and development commands
└── README.md                    # Project documentation
```

## 🔧 Middleware Stack

### Core Middleware
1. **Logger Middleware**: Structured request logging with zerolog
2. **Recovery Middleware**: Panic recovery and error handling
3. **CORS Middleware**: Cross-origin resource sharing configuration
4. **Rate Limiting**: Request rate limiting (100 req/sec, burst 200)
5. **Prometheus Metrics**: HTTP request metrics collection

### Security Middleware
1. **Authentication Middleware**: JWT token validation
2. **Authorization Middleware**: Role-based access control
3. **Request Validation**: Input validation and sanitization
4. **Error Handling**: Centralized error response formatting
5. **Performance Monitoring**: Request duration tracking

## 💻 Code Explanation

### Architecture Pattern
The project follows **Clean Architecture** principles with clear separation of concerns:

- **Handlers**: HTTP request/response handling
- **Services**: Business logic and orchestration
- **Repositories**: Data access and persistence
- **Models**: Domain entities and validation
- **Workers**: Background processing and concurrency

### Key Components

#### 1. Concurrent Processing System
```go
// Worker pool for high-performance transaction processing
type WorkerPool struct {
    workerCount int
    jobQueue    chan Job
    // ... atomic counters for statistics
}
```
- **Worker Pool**: 5 concurrent workers processing transactions
- **Job Queue**: Channel-based queue with 100 job capacity
- **Thread Safety**: Uses `sync.RWMutex` for balance operations
- **Atomic Counters**: Thread-safe statistics tracking

#### 2. Transaction Processing
```go
// Transaction job with state management
type TransactionJob struct {
    Transaction   *models.Transaction
    // ... repository dependencies
}
```
- **State Management**: Pending → Completed/Failed/Cancelled
- **Atomic Operations**: Database transactions for consistency
- **Audit Logging**: Complete audit trail for compliance
- **Error Handling**: Graceful failure handling and rollback

#### 3. Security Implementation
```go
// JWT-based authentication
func (s *UserService) Authenticate(ctx context.Context, req *models.LoginRequest) (*models.AuthResponse, error) {
    // Password validation with bcrypt
    // JWT token generation
    // Role-based authorization
}
```
- **Password Hashing**: bcrypt with salt
- **JWT Tokens**: Access (15min) and refresh (7 days) tokens
- **Role-Based Access**: Admin, User, Merchant roles
- **Input Validation**: Comprehensive request validation

#### 4. Database Design
```sql
-- Optimized schema with proper relationships
CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    from_user_id INTEGER REFERENCES users(id),
    to_user_id INTEGER REFERENCES users(id),
    amount BIGINT NOT NULL CHECK (amount > 0),
    -- ... constraints and indexes
);
```
- **Referential Integrity**: Foreign key constraints
- **Data Validation**: Check constraints for business rules
- **Performance**: Optimized indexes for common queries
- **Audit Trail**: Complete change tracking

### Monitoring & Observability

#### Prometheus Metrics
- **HTTP Metrics**: Request count, duration, status codes
- **Transaction Metrics**: Processing rates, success/failure counts
- **Worker Pool Metrics**: Queue size, active workers, job statistics
- **Database Metrics**: Connection pools, query performance

#### Structured Logging
- **Request Logging**: Method, path, status, latency
- **Error Logging**: Detailed error context and stack traces
- **Business Logging**: Transaction events, user actions
- **Performance Logging**: Slow query detection

## 🧪 Testing the Code

### Prerequisites
- Docker and Docker Compose
- Go 1.21+ (for local development)

### 1. Quick Start with Docker
```bash
# Clone the repository
git clone <repository-url>
cd insider-project

# Start all services
docker-compose up -d

# Check service status
docker-compose ps

# View logs
docker-compose logs -f app
```

### 2. Access Points
- **API**: http://localhost:8080
- **Grafana**: http://localhost:3000 (admin/admin)
- **Prometheus**: http://localhost:9090
- **PostgreSQL**: localhost:5432
- **Redis**: localhost:6379 (password: password)

### 3. API Testing

#### User Registration
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "role": "user"
  }'
```

#### User Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

#### Create Transaction (requires authentication)
```bash
curl -X POST http://localhost:8080/api/v1/transactions/credit \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token>" \
  -d '{
    "user_id": 1,
    "amount": 10000,
    "description": "Initial credit"
  }'
```

### 4. Unit Testing
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# Run specific test
go test ./internal/services -v
```

### 5. Load Testing
```bash
# Install hey (HTTP load testing tool)
go install github.com/rakyll/hey@latest

# Test API endpoints
hey -n 1000 -c 10 http://localhost:8080/health
hey -n 100 -c 5 -H "Authorization: Bearer <token>" http://localhost:8080/api/v1/balances/current
```

### 6. Monitoring Verification
```bash
# Check Prometheus targets
curl http://localhost:9090/api/v1/targets

# Check application metrics
curl http://localhost:8080/metrics

# Check Redis metrics
curl http://localhost:9121/metrics

# Check PostgreSQL metrics
curl http://localhost:9187/metrics
```

### 7. Database Testing
```bash
# Connect to PostgreSQL
docker exec -it insider-postgres psql -U postgres -d insider_project

# Run queries
SELECT * FROM users;
SELECT * FROM transactions;
SELECT * FROM balances;
SELECT * FROM audit_logs;
```

### 8. Performance Testing
```bash
# Monitor resource usage
docker stats

# Check worker pool statistics
curl http://localhost:8080/api/v1/transactions/stats

# Monitor logs for performance
docker-compose logs -f app | grep "duration"
```

### 9. Security Testing
```bash
# Test rate limiting
for i in {1..150}; do curl http://localhost:8080/health; done

# Test authentication
curl http://localhost:8080/api/v1/users

# Test input validation
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"invalid": "data"}'
```

### 10. Integration Testing
```bash
# Test complete transaction flow
# 1. Register user
# 2. Login
# 3. Credit account
# 4. Transfer funds
# 5. Check balances
# 6. View transaction history
```

## 🚀 Production Deployment

### Environment Variables
```bash
# Copy and configure environment
cp env.example .env

# Key variables to set:
JWT_SECRET=your-production-secret-key
DB_PASSWORD=secure-database-password
REDIS_PASSWORD=secure-redis-password
LOG_LEVEL=info
```

### Health Checks
- **Application**: `GET /health`
- **Database**: Connection pool status
- **Redis**: Connection and memory usage
- **Prometheus**: Target health status

### Monitoring Alerts
- High error rates
- Slow response times
- Database connection issues
- Memory usage thresholds
- Worker pool queue overflow

This comprehensive system provides enterprise-grade financial transaction processing with full observability, security, and scalability features.
