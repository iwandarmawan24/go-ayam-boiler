# Quick Reference - Skyhouse Go Boilerplate

Panduan cepat untuk task yang sering dilakukan.

---

## Perintah Dasar

```bash
# Build aplikasi
go build -o bin/main cmd/api/main.go

# Run aplikasi
go run cmd/api/main.go

# Run dengan hot reload (butuh air)
air

# Tidy dependencies
go mod tidy

# Format code
go fmt ./...

# Vet code
go vet ./...
```

---

## Docker Commands

```bash
# Start semua services
docker-compose up -d

# Stop semua services
docker-compose down

# Lihat logs
docker logs -f skyhouse-api
docker logs -f skyhouse-mysql
docker logs -f skyhouse-redis
docker logs -f skyhouse-rabbitmq

# Rebuild API
docker-compose build api

# Restart service tertentu
docker-compose restart api

# Hapus semua (termasuk volumes)
docker-compose down -v
```

---

## Database Management

```bash
# Masuk ke MySQL container
docker exec -it skyhouse-mysql mysql -uroot -psecret skyhouse

# Export database
docker exec skyhouse-mysql mysqldump -uroot -psecret skyhouse > backup.sql

# Import database
docker exec -i skyhouse-mysql mysql -uroot -psecret skyhouse < backup.sql

# Run migration manual
docker exec skyhouse-mysql mysql -uroot -psecret skyhouse -e "$(cat migrations/000002_*.up.sql)"

# Cek tables
docker exec skyhouse-mysql mysql -uroot -psecret skyhouse -e "SHOW TABLES;"
```

### SQL Queries Umum

```sql
-- Lihat semua users
SELECT * FROM users;

-- Hapus user
DELETE FROM users WHERE id = 1;

-- Reset auto increment
ALTER TABLE users AUTO_INCREMENT = 1;

-- Describe table structure
DESCRIBE users;
```

---

## Redis Commands

```bash
# Masuk ke Redis
docker exec -it skyhouse-redis redis-cli

# Cek semua keys
KEYS *

# Get value
GET product:1

# Delete key
DEL product:1

# Clear semua data
FLUSHALL

# Info
INFO
```

---

## RabbitMQ

```bash
# Management UI
http://localhost:15672
Username: guest
Password: guest

# List queues via CLI
docker exec skyhouse-rabbitmq rabbitmqctl list_queues

# List exchanges
docker exec skyhouse-rabbitmq rabbitmqctl list_exchanges
```

---

## Testing API

### Register User

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "name": "John Doe"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'

# Simpan token
TOKEN="eyJhbGc..."
```

### Protected Endpoints

```bash
# Get all users
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $TOKEN"

# Get user by ID
curl http://localhost:8080/api/v1/users/1 \
  -H "Authorization: Bearer $TOKEN"

# Update user
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "newemail@example.com",
    "name": "Jane Doe"
  }'

# Delete user
curl -X DELETE http://localhost:8080/api/v1/users/1 \
  -H "Authorization: Bearer $TOKEN"
```

### Health Check

```bash
curl http://localhost:8080/health | jq
```

---

## File Structure Reference

```
skyhouse-go/
├── cmd/api/main.go              # Entry point, wire semua dependencies
├── internal/
│   ├── config/                  # Load config dari .env
│   ├── domain/                  # Core business
│   │   ├── entity/              # Struct entities
│   │   └── repository/          # Interface contracts
│   ├── usecase/                 # Business logic
│   ├── delivery/
│   │   ├── http/
│   │   │   ├── handler/         # HTTP handlers
│   │   │   ├── middleware/      # Auth, CORS, Logger
│   │   │   └── router.go        # Route definitions
│   │   └── messaging/           # RabbitMQ pub/sub
│   └── infrastructure/
│       ├── mysql/               # MySQL implementation
│       ├── redis/               # Redis implementation
│       └── rabbitmq/            # RabbitMQ implementation
├── pkg/                         # Public utilities
│   ├── jwt/                     # JWT helper
│   ├── validator/               # Request validation
│   └── response/                # Response helper
└── migrations/                  # SQL migrations
```

---

## Common Patterns

### Tambah Entity Baru

```bash
# 1. Buat entity
touch internal/domain/entity/product.go

# 2. Buat repository interface
touch internal/domain/repository/product_repository.go

# 3. Implementasi repository
touch internal/infrastructure/mysql/product_repository_impl.go

# 4. Buat migration
make migrate-create NAME=create_products_table

# 5. Buat use case
touch internal/usecase/product_usecase.go

# 6. Buat handler
touch internal/delivery/http/handler/product_handler.go

# 7. Update router.go dan main.go
```

### Response Format

```json
// Success
{
  "success": true,
  "message": "operation successful",
  "data": { ... }
}

// Error
{
  "success": false,
  "error": "error message"
}
```

---

## Environment Variables

```bash
# Server
PORT=8080

# Database
DB_HOST=mysql (atau localhost untuk local dev)
DB_PORT=3306
DB_USER=root
DB_PASSWORD=secret
DB_NAME=skyhouse

# Redis
REDIS_HOST=redis (atau localhost)
REDIS_PORT=6379
REDIS_PASSWORD=

# RabbitMQ
RABBITMQ_HOST=rabbitmq (atau localhost)
RABBITMQ_PORT=5672
RABBITMQ_USER=guest
RABBITMQ_PASSWORD=guest

# JWT
JWT_SECRET=your-secret-key-change-in-production
JWT_EXPIRATION=24h
```

---

## Troubleshooting

### Port sudah digunakan

```bash
# Cek process yang pakai port
lsof -i :8080

# Kill process
kill -9 <PID>
```

### Database connection error

```bash
# Cek MySQL running
docker ps | grep mysql

# Restart MySQL
docker restart skyhouse-mysql

# Cek logs
docker logs skyhouse-mysql
```

### Migration error

```bash
# Reset database (HATI-HATI!)
docker exec skyhouse-mysql mysql -uroot -psecret -e "DROP DATABASE skyhouse; CREATE DATABASE skyhouse;"

# Run ulang migrations
for file in migrations/*.up.sql; do
  docker exec -i skyhouse-mysql mysql -uroot -psecret skyhouse < "$file"
done
```

### Go modules error

```bash
# Clear cache
go clean -modcache

# Tidy up
go mod tidy

# Download ulang
go mod download
```

---

## Development Tools

### Install Air (hot reload)

```bash
go install github.com/cosmtrek/air@latest

# Buat .air.toml
air init

# Run dengan hot reload
air
```

### Install golang-migrate

```bash
# MacOS
brew install golang-migrate

# Linux
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.15.2/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/

# Atau via Go
go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

---

## Git Workflow

```bash
# Create feature branch
git checkout -b feature/product-management

# Commit changes
git add .
git commit -m "feat: add product management endpoints"

# Push to remote
git push origin feature/product-management

# Create PR
gh pr create --title "Add product management" --body "Implements CRUD for products"
```

---

## Useful SQL Snippets

```sql
-- Buat user baru langsung
INSERT INTO users (email, password, name, created_at, updated_at)
VALUES ('test@example.com', '$2a$10$...hashed...', 'Test User', NOW(), NOW());

-- Update password user
UPDATE users SET password = '$2a$10$...hashed...' WHERE email = 'test@example.com';

-- Lihat struktur lengkap database
SELECT TABLE_NAME, COLUMN_NAME, DATA_TYPE, IS_NULLABLE
FROM INFORMATION_SCHEMA.COLUMNS
WHERE TABLE_SCHEMA = 'skyhouse'
ORDER BY TABLE_NAME, ORDINAL_POSITION;

-- Check index
SHOW INDEX FROM users;
```

---

## Performance Tips

```bash
# Profile aplikasi
go test -cpuprofile=cpu.prof -memprofile=mem.prof -bench=.

# Analisis
go tool pprof cpu.prof

# Check memory leaks
go test -memprofile=mem.prof
go tool pprof mem.prof
```

---

## Security Checklist

- [ ] Update JWT_SECRET di production
- [ ] Update database password di production
- [ ] Enable HTTPS di production
- [ ] Gunakan environment variables, jangan hardcode
- [ ] Validasi semua input user
- [ ] Implement rate limiting untuk API
- [ ] Log semua authentication attempts
- [ ] Regular security updates untuk dependencies

---

## Production Deployment

```bash
# Build binary
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

# Build Docker image
docker build -t skyhouse-api:latest -f docker/Dockerfile .

# Push to registry
docker tag skyhouse-api:latest registry.example.com/skyhouse-api:latest
docker push registry.example.com/skyhouse-api:latest

# Deploy (contoh dengan docker-compose di server)
scp docker-compose.yml server:/opt/skyhouse/
ssh server "cd /opt/skyhouse && docker-compose pull && docker-compose up -d"
```

---

## Monitoring

```bash
# Check API health
curl http://localhost:8080/health

# Monitor logs
docker logs -f --tail=100 skyhouse-api

# Monitor resources
docker stats

# Check database size
docker exec skyhouse-mysql mysql -uroot -psecret -e "
SELECT
  table_schema AS 'Database',
  SUM(data_length + index_length) / 1024 / 1024 AS 'Size (MB)'
FROM information_schema.tables
WHERE table_schema = 'skyhouse'
GROUP BY table_schema;
"
```

---

**Tip**: Bookmark file ini dan gunakan sebagai referensi cepat! 📌
