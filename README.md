# Skyhouse Go - REST API Boilerplate

Production-ready Go REST API boilerplate with Clean Architecture, featuring MySQL, RabbitMQ, Redis, JWT authentication, and comprehensive DevOps tooling.

## Features

- Clean Architecture structure
- MySQL database with connection pooling
- Redis caching layer
- RabbitMQ message broker
- JWT-based authentication
- Database migrations
- Health check endpoints
- Graceful shutdown
- Docker and Docker Compose setup
- Comprehensive error handling
- Request validation
- CORS and logging middleware

## Technology Stack

- **Language**: Go 1.23+
- **Framework**: Standard library (net/http + gorilla/mux)
- **Database**: MySQL 8.0
- **Cache**: Redis 7.x
- **Message Broker**: RabbitMQ 3.x
- **Migration**: golang-migrate
- **Authentication**: JWT (golang-jwt/jwt)

## Project Structure

```
skyhouse-go/
├── cmd/api/              # Application entry point
├── internal/
│   ├── config/           # Configuration management
│   ├── domain/           # Enterprise business rules
│   │   ├── entity/       # Domain entities
│   │   └── repository/   # Repository interfaces
│   ├── usecase/          # Application business rules
│   ├── delivery/         # Interface adapters
│   │   ├── http/         # HTTP handlers, middleware, router
│   │   └── messaging/    # RabbitMQ publisher/consumer
│   └── infrastructure/   # Frameworks & drivers
│       ├── mysql/        # MySQL implementation
│       ├── redis/        # Redis implementation
│       └── rabbitmq/     # RabbitMQ implementation
├── pkg/                  # Public libraries
│   ├── jwt/              # JWT utilities
│   ├── validator/        # Request validation
│   └── response/         # Response helpers
├── migrations/           # Database migrations
├── docker/               # Docker files
├── docker-compose.yml
├── Makefile
└── .env
```

## Getting Started

### Prerequisites

- Go 1.23 or higher
- Docker and Docker Compose
- Make (optional, for convenience)

### Installation

1. Clone the repository:
```bash
cd skyhouse-go
```

2. Copy environment file:
```bash
cp .env.example .env
```

3. Install dependencies:
```bash
go mod download
```

4. Install migration tool:
```bash
make install-tools
```

### Running the Application

#### Using Docker Compose (Recommended)

1. Start all services:
```bash
make docker-up
```

2. Run migrations:
```bash
make migrate-up
```

3. The API will be available at `http://localhost:8080`

#### Running Locally

1. Start infrastructure services only:
```bash
docker-compose up mysql redis rabbitmq -d
```

2. Run migrations:
```bash
make migrate-up
```

3. Run the application:
```bash
make run
```

### Available Make Commands

```bash
make help           # Show all available commands
make run            # Run the application
make build          # Build the binary
make test           # Run tests
make docker-up      # Start Docker services
make docker-down    # Stop Docker services
make docker-logs    # View Docker logs
make migrate-up     # Run database migrations
make migrate-down   # Rollback database migrations
make migrate-create # Create new migration
make clean          # Clean build artifacts
make install-tools  # Install development tools
```

## API Endpoints

### Authentication

#### Register
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123",
  "name": "John Doe"
}
```

#### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

Response:
```json
{
  "success": true,
  "message": "login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {
      "id": 1,
      "email": "user@example.com",
      "name": "John Doe"
    }
  }
}
```

### Users (Protected Routes)

All user endpoints require JWT token in Authorization header:
```
Authorization: Bearer <token>
```

#### Get User
```http
GET /api/v1/users/{id}
```

#### List Users
```http
GET /api/v1/users?limit=10&offset=0
```

#### Update User
```http
PUT /api/v1/users/{id}
Content-Type: application/json

{
  "email": "newemail@example.com",
  "name": "Jane Doe"
}
```

#### Delete User
```http
DELETE /api/v1/users/{id}
```

### Health Check

```http
GET /health
```

Response:
```json
{
  "status": "healthy",
  "services": {
    "database": "healthy",
    "redis": "healthy",
    "rabbitmq": "healthy"
  }
}
```

## Database Migrations

### Create a new migration
```bash
make migrate-create NAME=add_users_table
```

### Run migrations
```bash
make migrate-up
```

### Rollback migrations
```bash
make migrate-down
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| PORT | Server port | 8080 |
| DB_HOST | MySQL host | mysql |
| DB_PORT | MySQL port | 3306 |
| DB_USER | MySQL user | root |
| DB_PASSWORD | MySQL password | secret |
| DB_NAME | Database name | skyhouse |
| REDIS_HOST | Redis host | redis |
| REDIS_PORT | Redis port | 6379 |
| REDIS_PASSWORD | Redis password | (empty) |
| RABBITMQ_HOST | RabbitMQ host | rabbitmq |
| RABBITMQ_PORT | RabbitMQ port | 5672 |
| RABBITMQ_USER | RabbitMQ user | guest |
| RABBITMQ_PASSWORD | RabbitMQ password | guest |
| JWT_SECRET | JWT secret key | your-secret-key |
| JWT_EXPIRATION | Token expiration | 24h |
| APP_ENV | Environment | development |

## RabbitMQ Management

Access RabbitMQ Management UI at `http://localhost:15672`
- Username: guest
- Password: guest

## Docker Services

- **API**: http://localhost:8080
- **MySQL**: localhost:3306
- **Redis**: localhost:6379
- **RabbitMQ**: localhost:5672
- **RabbitMQ Management**: http://localhost:15672

## Development

### Project Architecture

This project follows Clean Architecture principles:

1. **Domain Layer** (`internal/domain`): Contains business entities and repository interfaces
2. **Use Case Layer** (`internal/usecase`): Contains application business logic
3. **Delivery Layer** (`internal/delivery`): Contains HTTP handlers and messaging consumers
4. **Infrastructure Layer** (`internal/infrastructure`): Contains implementation of external services

### Adding a New Feature

1. Define entity in `internal/domain/entity`
2. Define repository interface in `internal/domain/repository`
3. Implement repository in `internal/infrastructure`
4. Create use case in `internal/usecase`
5. Create HTTP handler in `internal/delivery/http/handler`
6. Add routes in `internal/delivery/http/router.go`
7. Create migration if needed

## Testing

```bash
make test
```

## Building for Production

```bash
make build
```

Binary will be created at `bin/main`

## License

MIT

## Development Guides

Panduan lengkap untuk mengembangkan aplikasi ini:

- **[DEVELOPMENT_GUIDE.md](DEVELOPMENT_GUIDE.md)** - Panduan lengkap menambah entity, fitur, dan endpoint baru (Bahasa Indonesia)
- **[QUICK_REFERENCE.md](QUICK_REFERENCE.md)** - Quick reference untuk perintah dan pattern yang sering digunakan
- **[STATUS.md](STATUS.md)** - Status terkini dan hasil testing
- **[QUICKSTART.md](QUICKSTART.md)** - Panduan quick start untuk mulai development

## Architecture Flow

```
HTTP Request
    ↓
Router (middleware: CORS, Auth, Logger)
    ↓
Handler (delivery/http)
    ↓
Use Case (business logic)
    ↓
Repository Interface (domain)
    ↓
Repository Implementation (infrastructure)
    ↓
Database / Cache / Message Broker
```

## Adding New Features

Lihat [DEVELOPMENT_GUIDE.md](DEVELOPMENT_GUIDE.md) untuk panduan lengkap. Ringkasan:

1. Buat entity di `internal/domain/entity/`
2. Buat repository interface di `internal/domain/repository/`
3. Implementasi repository di `internal/infrastructure/`
4. Buat migration di `migrations/`
5. Buat use case di `internal/usecase/`
6. Buat handler di `internal/delivery/http/handler/`
7. Update router di `internal/delivery/http/router.go`
8. Wire up di `cmd/api/main.go`

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
