# Insider Project - Financial Transaction System

A comprehensive Go-based financial transaction system with concurrent processing, real-time monitoring, and high availability features.

## Features

### Core Functionality
- **User Management**: Registration, authentication, role-based authorization
- **Transaction Processing**: Credit, debit, and transfer operations
- **Balance Management**: Real-time balance tracking and history
- **Concurrent Processing**: Worker pool for high-performance transaction processing
- **Audit Logging**: Complete audit trail for all operations

### Technical Features
- **RESTful API**: Clean, well-documented API endpoints
- **Database**: PostgreSQL with proper indexing and relationships
- **Caching**: Redis for performance optimization
- **Monitoring**: Prometheus metrics and Grafana dashboards
- **Docker**: Complete containerization with docker-compose
- **Security**: JWT authentication, rate limiting, CORS
- **Logging**: Structured logging with zerolog

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   HTTP Server   │    │  Worker Pool    │    │   PostgreSQL    │
│   (Gin Router)  │───▶│  (Concurrent)   │───▶│   (Database)    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Middleware    │    │   Services      │    │   Redis Cache   │
│   (Auth, CORS)  │    │   (Business)    │    │   (Performance) │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## Quick Start

### Prerequisites
- Docker and Docker Compose
- Go 1.21+ (for local development)

### Using Docker Compose (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd insider-project
   ```

2. **Start all services**
   ```bash
   docker-compose up -d
   ```

3. **Access the application**
   - API: http://localhost:8080
   - Grafana: http://localhost:3000 (admin/admin)
   - Prometheus: http://localhost:9090

### Local Development

1. **Install dependencies**
   ```bash
   go mod download
   ```

2. **Set up environment**
   ```bash
   cp env.example .env
   # Edit .env with your configuration
   ```

3. **Start PostgreSQL and Redis**
   ```bash
   docker-compose up -d postgres redis
   ```

4. **Run the application**
   ```bash
   go run main.go
   ```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Token refresh

### User Management
- `GET /api/v1/users` - List users
- `GET /api/v1/users/{id}` - Get user by ID
- `PUT /api/v1/users/{id}` - Update user
- `DELETE /api/v1/users/{id}` - Delete user

### Transactions
- `POST /api/v1/transactions/credit` - Credit account
- `POST /api/v1/transactions/debit` - Debit account
- `POST /api/v1/transactions/transfer` - Transfer funds
- `GET /api/v1/transactions/history` - Transaction history
- `GET /api/v1/transactions/{id}` - Get transaction
- `DELETE /api/v1/transactions/{id}` - Cancel transaction

### Balances
- `GET /api/v1/balances/current` - Current balance
- `GET /api/v1/balances/historical` - Balance history
- `GET /api/v1/balances/at-time` - Balance at specific time

## Database Schema

### Users Table
```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### Transactions Table
```sql
CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    from_user_id INTEGER REFERENCES users(id),
    to_user_id INTEGER REFERENCES users(id),
    amount BIGINT NOT NULL CHECK (amount > 0),
    type VARCHAR(20) NOT NULL CHECK (type IN ('credit', 'debit', 'transfer')),
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### Balances Table
```sql
CREATE TABLE balances (
    user_id INTEGER PRIMARY KEY REFERENCES users(id),
    amount BIGINT NOT NULL DEFAULT 0 CHECK (amount >= 0),
    last_updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### Audit Logs Table
```sql
CREATE TABLE audit_logs (
    id SERIAL PRIMARY KEY,
    entity_type VARCHAR(50) NOT NULL,
    entity_id BIGINT NOT NULL,
    action VARCHAR(50) NOT NULL,
    details JSONB,
    user_id INTEGER REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

## Configuration

The application uses environment variables for configuration. See `env.example` for all available options.

### Key Configuration Options
- `SERVER_PORT`: HTTP server port (default: 8080)
- `DB_HOST`: Database host (default: localhost)
- `DB_PASSWORD`: Database password
- `JWT_SECRET`: JWT signing secret
- `LOG_LEVEL`: Logging level (debug, info, warn, error)

## Monitoring

### Prometheus Metrics
The application exposes Prometheus metrics at `/metrics`:
- HTTP request metrics
- Transaction processing metrics
- Worker pool metrics
- Database connection metrics

### Grafana Dashboards
Pre-configured dashboards for:
- Application performance
- Transaction volumes
- Error rates
- System health

## Development

### Project Structure
```
insider-project/
├── cmd/                    # Application entry points
├── internal/               # Private application code
│   ├── config/            # Configuration management
│   ├── database/          # Database setup and migrations
│   ├── handlers/          # HTTP handlers
│   ├── middleware/        # HTTP middleware
│   ├── models/            # Domain models
│   ├── repository/        # Data access layer
│   ├── server/            # HTTP server setup
│   ├── services/          # Business logic
│   └── worker/            # Concurrent processing
├── pkg/                   # Public library code
├── monitoring/            # Monitoring configuration
├── scripts/               # Database scripts
├── docker-compose.yml     # Docker services
├── Dockerfile            # Application container
└── README.md             # This file
```

### Running Tests
```bash
go test ./...
```

### Building
```bash
go build -o insider-project main.go
```

## Security Considerations

- Passwords are hashed using bcrypt
- JWT tokens for authentication
- Rate limiting to prevent abuse
- CORS configuration
- Input validation and sanitization
- SQL injection prevention through parameterized queries

## Performance Features

- Worker pool for concurrent transaction processing
- Database connection pooling
- Redis caching layer
- Optimized database indexes
- Prometheus metrics for monitoring

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.
