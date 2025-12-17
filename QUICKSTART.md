# Quick Start Guide

Get the API running in 3 simple steps:

## Step 1: Start Services

```bash
make docker-up
```

This will start:
- MySQL (port 3306)
- Redis (port 6379)
- RabbitMQ (port 5672, Management UI: 15672)

## Step 2: Run Migrations

```bash
make migrate-up
```

## Step 3: Start the API

```bash
make run
```

The API will be available at `http://localhost:8080`

## Test the API

### 1. Register a user
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123",
    "name": "Test User"
  }'
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

Save the token from the response.

### 3. Get Users (Protected)
```bash
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### 4. Health Check
```bash
curl http://localhost:8080/health
```

## Stop Services

```bash
make docker-down
```

## Troubleshooting

**Services won't start?**
- Check if ports 3306, 6379, 5672, 8080 are available
- Run `docker-compose ps` to see service status

**Migration fails?**
- Wait a few seconds after `docker-up` for MySQL to be ready
- Check MySQL is running: `docker-compose logs mysql`

**Need to install migration tool?**
```bash
make install-tools
```

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Explore the code structure in `internal/`
- Add your own features following Clean Architecture
- Check RabbitMQ Management UI at http://localhost:15672 (guest/guest)
