# Arsitektur Clean Architecture - Skyhouse Go

Penjelasan detail tentang bagaimana setiap layer berkomunikasi.

---

## Diagram Layer

```
┌─────────────────────────────────────────────────────────────┐
│                      HTTP REQUEST                            │
│                 (curl, browser, mobile app)                  │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────┐
│                    MIDDLEWARE                                │
│   • Recovery (panic handler)                                 │
│   • CORS (cross-origin)                                      │
│   • Logger (request/response logging)                        │
│   • Auth (JWT validation) ← untuk protected routes          │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────┐
│                    ROUTER                                    │
│   internal/delivery/http/router.go                           │
│   • Route mapping                                            │
│   • Middleware assignment                                    │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────┐
│                   HANDLER                                    │
│   internal/delivery/http/handler/*.go                        │
│   • Parse request                                            │
│   • Validate input                                           │
│   • Call use case                                            │
│   • Format response                                          │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────┐
│                   USE CASE                                   │
│   internal/usecase/*.go                                      │
│   • Business logic                                           │
│   • Orchestrate repositories                                 │
│   • Business validation                                      │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────┐
│             REPOSITORY INTERFACE                             │
│   internal/domain/repository/*.go                            │
│   • Contract / Interface definition                          │
│   • No implementation here                                   │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────┐
│          REPOSITORY IMPLEMENTATION                           │
│   internal/infrastructure/mysql/*.go                         │
│   internal/infrastructure/redis/*.go                         │
│   • Actual database queries                                  │
│   • Cache operations                                         │
│   • External service calls                                   │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────┐
│              EXTERNAL SERVICES                               │
│   • MySQL Database                                           │
│   • Redis Cache                                              │
│   • RabbitMQ Message Broker                                  │
└─────────────────────────────────────────────────────────────┘
```

---

## Contoh Flow: Create Product

Mari lihat bagaimana request "Create Product" mengalir melalui semua layer:

### 1. HTTP Request
```http
POST /api/v1/products
Authorization: Bearer eyJhbGc...
Content-Type: application/json

{
  "name": "Laptop Gaming",
  "description": "High performance laptop",
  "price": 15000000,
  "stock": 10,
  "category_id": 1
}
```

### 2. Router (`internal/delivery/http/router.go`)
```go
products := api.PathPrefix("/products").Subrouter()
products.Use(middleware.Auth(rt.jwtService))  // ← JWT validation
products.HandleFunc("", rt.productHandler.Create).Methods("POST")
```

**Yang terjadi:**
- Router menerima request
- Middleware Auth memvalidasi JWT token
- Jika valid, lanjut ke handler

### 3. Handler (`internal/delivery/http/handler/product_handler.go`)
```go
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
    // 1. Parse request body
    var req CreateProductRequest
    if err := validator.DecodeJSON(r, &req); err != nil {
        response.Error(w, http.StatusBadRequest, err.Error())
        return
    }

    // 2. Buat entity dari request
    product := &entity.Product{
        Name:        req.Name,
        Description: req.Description,
        Price:       req.Price,
        Stock:       req.Stock,
        CategoryID:  req.CategoryID,
    }

    // 3. Call use case
    err := h.productUsecase.CreateProduct(r.Context(), product)
    if err != nil {
        response.Error(w, http.StatusBadRequest, err.Error())
        return
    }

    // 4. Return response
    response.Success(w, http.StatusCreated, "product created", product)
}
```

**Yang terjadi:**
- Parse JSON dari request body
- Validasi format input
- Konversi ke domain entity
- Panggil use case
- Format response

### 4. Use Case (`internal/usecase/product_usecase.go`)
```go
func (u *ProductUsecase) CreateProduct(ctx context.Context, product *entity.Product) error {
    // 1. Business validation
    if product.Name == "" {
        return fmt.Errorf("product name is required")
    }
    if product.Price < 0 {
        return fmt.Errorf("price must be positive")
    }
    if product.Stock < 0 {
        return fmt.Errorf("stock cannot be negative")
    }

    // 2. Business logic tambahan (contoh: auto-generate SKU)
    // product.SKU = generateSKU(product.Name)

    // 3. Save to database via repository
    err := u.productRepo.Create(ctx, product)
    if err != nil {
        return fmt.Errorf("failed to create product: %w", err)
    }

    // 4. Publish event ke message broker (opsional)
    // u.eventPublisher.Publish(ctx, "products", "product.created", product)

    // 5. Invalidate cache (jika perlu)
    // u.cacheRepo.Delete(ctx, "products:list")

    return nil
}
```

**Yang terjadi:**
- Validasi business rules
- Business logic (tidak hanya CRUD)
- Orchestrate multiple repositories
- Publish events
- Manage cache

### 5. Repository Interface (`internal/domain/repository/product_repository.go`)
```go
type ProductRepository interface {
    Create(ctx context.Context, product *entity.Product) error
    GetByID(ctx context.Context, id int64) (*entity.Product, error)
    List(ctx context.Context, limit, offset int) ([]*entity.Product, error)
    Update(ctx context.Context, product *entity.Product) error
    Delete(ctx context.Context, id int64) error
}
```

**Yang terjadi:**
- Hanya definisi contract
- Use case hanya tau interface ini
- Tidak tau implementasinya MySQL/PostgreSQL/MongoDB

### 6. Repository Implementation (`internal/infrastructure/mysql/product_repository_impl.go`)
```go
func (r *ProductRepositoryImpl) Create(ctx context.Context, product *entity.Product) error {
    query := `
        INSERT INTO products (name, description, price, stock, category_id, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, NOW(), NOW())
    `

    result, err := r.db.DB.ExecContext(ctx, query,
        product.Name,
        product.Description,
        product.Price,
        product.Stock,
        product.CategoryID,
    )
    if err != nil {
        return fmt.Errorf("failed to create product: %w", err)
    }

    id, err := result.LastInsertId()
    if err != nil {
        return fmt.Errorf("failed to get last insert id: %w", err)
    }

    product.ID = id
    return nil
}
```

**Yang terjadi:**
- Actual SQL query
- Database interaction
- Error handling
- Return data

### 7. Response
```json
{
  "success": true,
  "message": "product created",
  "data": {
    "id": 1,
    "name": "Laptop Gaming",
    "description": "High performance laptop",
    "price": 15000000,
    "stock": 10,
    "category_id": 1,
    "created_at": "2025-12-17T07:00:00Z",
    "updated_at": "2025-12-17T07:00:00Z"
  }
}
```

---

## Dependency Direction

**Aturan penting:** Dependencies selalu mengarah ke dalam (ke domain)

```
delivery → usecase → domain ← infrastructure
   ↓         ↓         ↑           ↑
  pkg ←─────────┘      │           │
                       └───────────┘
```

**Artinya:**
- ✅ Handler boleh import use case
- ✅ Use case boleh import repository interface (domain)
- ✅ Infrastructure implements domain interfaces
- ❌ Domain TIDAK boleh import infrastructure
- ❌ Use case TIDAK boleh import handler
- ❌ Domain TIDAK boleh import usecase

---

## Dependency Injection

Semua dependencies di-inject di `cmd/api/main.go`:

```go
func main() {
    // 1. Initialize infrastructure
    db := mysql.NewDatabase(dsn)
    cache := redis.NewCache(addr)
    rmq := rabbitmq.NewRabbitMQ(url)

    // 2. Initialize repositories
    userRepo := mysql.NewUserRepository(db)
    productRepo := mysql.NewProductRepository(db)
    cacheRepo := redis.NewCacheRepository(cache)

    // 3. Initialize use cases (inject repositories)
    userUsecase := usecase.NewUserUsecase(userRepo)
    productUsecase := usecase.NewProductUsecase(productRepo, cacheRepo)

    // 4. Initialize handlers (inject use cases)
    userHandler := handler.NewUserHandler(userUsecase)
    productHandler := handler.NewProductHandler(productUsecase)

    // 5. Initialize router (inject handlers)
    router := http.NewRouter(userHandler, productHandler, ...)

    // 6. Start server
    srv := &http.Server{Handler: router.Setup()}
    srv.ListenAndServe()
}
```

---

## Keuntungan Clean Architecture

### 1. Testability
```go
// Mock repository untuk testing use case
type MockProductRepository struct {
    products []*entity.Product
}

func (m *MockProductRepository) Create(ctx context.Context, p *entity.Product) error {
    p.ID = int64(len(m.products) + 1)
    m.products = append(m.products, p)
    return nil
}

// Test use case tanpa database
func TestProductUsecase_Create(t *testing.T) {
    mockRepo := &MockProductRepository{}
    usecase := NewProductUsecase(mockRepo, nil)

    product := &entity.Product{Name: "Test", Price: 100}
    err := usecase.CreateProduct(context.Background(), product)

    assert.NoError(t, err)
    assert.Equal(t, int64(1), product.ID)
}
```

### 2. Flexibility
```go
// Ganti database dari MySQL ke PostgreSQL?
// Cukup buat PostgreSQL implementation

type PostgresProductRepository struct {
    db *PostgresDB
}

func (r *PostgresProductRepository) Create(ctx context.Context, product *entity.Product) error {
    // PostgreSQL implementation
}

// Use case tidak perlu diubah!
// Handler tidak perlu diubah!
// Hanya ganti di main.go:
productRepo := postgres.NewProductRepository(db) // was: mysql.New...
```

### 3. Maintainability
```go
// Setiap layer punya tanggung jawab jelas:

// Handler: HTTP concerns saja
func (h *Handler) Create(w, r) {
    // Parse, validate, format
}

// Use case: Business logic saja
func (u *Usecase) Create(product) {
    // Validasi bisnis, orchestrate
}

// Repository: Database saja
func (r *Repo) Create(product) {
    // SQL query
}
```

### 4. Scalability
```go
// Tambah cache layer? Easy!
func (u *ProductUsecase) GetByID(ctx context.Context, id int64) (*entity.Product, error) {
    // Try cache first
    cacheKey := fmt.Sprintf("product:%d", id)
    if cached, err := u.cacheRepo.Get(ctx, cacheKey); err == nil {
        return parseProduct(cached), nil
    }

    // Not in cache, get from DB
    product, err := u.productRepo.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // Save to cache
    u.cacheRepo.Set(ctx, cacheKey, product, 5*time.Minute)

    return product, nil
}
```

---

## Anti-Patterns (JANGAN LAKUKAN!)

### ❌ Handler langsung akses database
```go
// WRONG!
func (h *UserHandler) GetUser(w, r) {
    id := mux.Vars(r)["id"]
    row := h.db.QueryRow("SELECT * FROM users WHERE id = ?", id)
    // ...
}
```

### ❌ Use case import handler
```go
// WRONG!
package usecase

import "skyhouse-go/internal/delivery/http/handler"  // ❌

func (u *UserUsecase) Create(user *entity.User) {
    // ...
}
```

### ❌ Domain import infrastructure
```go
// WRONG!
package entity

import "skyhouse-go/internal/infrastructure/mysql"  // ❌

type User struct {
    // ...
}
```

### ❌ Business logic di handler
```go
// WRONG!
func (h *ProductHandler) Create(w, r) {
    var req Request
    json.NewDecoder(r.Body).Decode(&req)

    // ❌ Business logic di handler
    if req.Price < 0 {
        response.Error(w, 400, "price must be positive")
        return
    }

    // ❌ Langsung call repository
    h.productRepo.Create(ctx, product)
}
```

---

## Best Practices

### ✅ Thin Handlers
```go
func (h *Handler) Create(w, r) {
    var req Request
    validator.DecodeJSON(r, &req)        // Parse
    product := toEntity(req)              // Convert
    err := h.usecase.Create(ctx, product) // Delegate
    response.Success(w, 201, product)     // Format
}
```

### ✅ Fat Use Cases
```go
func (u *Usecase) Create(ctx, product) error {
    // Semua business logic di sini
    if !u.validateStock(product) { return err }
    if !u.checkCategory(product.CategoryID) { return err }

    if err := u.repo.Create(ctx, product); err != nil {
        return err
    }

    u.publishEvent("product.created", product)
    u.invalidateCache("products:list")

    return nil
}
```

### ✅ Simple Repositories
```go
func (r *Repo) Create(ctx, product) error {
    // Hanya database operation
    _, err := r.db.ExecContext(ctx, query, args...)
    return err
}
```

---

## Summary

| Layer | Tanggung Jawab | Contoh File |
|-------|---------------|-------------|
| **Handler** | HTTP protocol, parsing, formatting | `handler/product_handler.go` |
| **Use Case** | Business logic, orchestration | `usecase/product_usecase.go` |
| **Repository** | Data access | `infrastructure/mysql/product_repository_impl.go` |
| **Entity** | Domain model | `domain/entity/product.go` |
| **Middleware** | Cross-cutting concerns | `middleware/auth.go` |

**Aturan Emas:**
1. Dependencies mengarah ke dalam (ke domain)
2. Domain tidak depend pada apapun
3. Use case orkestrasi business logic
4. Handler hanya HTTP concerns
5. Repository hanya data access

---

Dengan arsitektur ini, aplikasi Anda akan:
- ✅ Mudah di-test
- ✅ Mudah di-maintain
- ✅ Mudah di-scale
- ✅ Fleksibel untuk perubahan
- ✅ Clean dan terorganisir

🚀 Happy coding!
