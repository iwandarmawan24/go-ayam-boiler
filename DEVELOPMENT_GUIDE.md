# Panduan Pengembangan - Skyhouse Go Boilerplate

Panduan lengkap untuk menambahkan entity, fitur, dan endpoint baru mengikuti Clean Architecture.

---

## Daftar Isi
1. [Menambah Entity Baru](#1-menambah-entity-baru)
2. [Menambah Fitur/Feature Baru](#2-menambah-fitur-baru)
3. [Menambah Endpoint Baru](#3-menambah-endpoint-baru)
4. [Contoh Kasus Lengkap](#4-contoh-kasus-lengkap)
5. [Best Practices](#5-best-practices)

---

## 1. Menambah Entity Baru

Entity adalah objek domain bisnis Anda (misalnya: Product, Order, Article, dll).

### Langkah 1: Buat Entity

**File**: `internal/domain/entity/nama_entity.go`

```go
// Contoh: internal/domain/entity/product.go
package entity

import "time"

type Product struct {
    ID          int64     `json:"id"`
    Name        string    `json:"name"`
    Description string    `json:"description"`
    Price       float64   `json:"price"`
    Stock       int       `json:"stock"`
    CategoryID  int64     `json:"category_id"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

### Langkah 2: Buat Repository Interface

**File**: `internal/domain/repository/nama_repository.go`

```go
// Contoh: internal/domain/repository/product_repository.go
package repository

import (
    "context"
    "skyhouse-go/internal/domain/entity"
)

type ProductRepository interface {
    Create(ctx context.Context, product *entity.Product) error
    GetByID(ctx context.Context, id int64) (*entity.Product, error)
    List(ctx context.Context, limit, offset int) ([]*entity.Product, error)
    Update(ctx context.Context, product *entity.Product) error
    Delete(ctx context.Context, id int64) error
    GetByCategory(ctx context.Context, categoryID int64) ([]*entity.Product, error)
}
```

### Langkah 3: Implementasi Repository (MySQL)

**File**: `internal/infrastructure/mysql/nama_repository_impl.go`

```go
// Contoh: internal/infrastructure/mysql/product_repository_impl.go
package mysql

import (
    "context"
    "database/sql"
    "fmt"
    "skyhouse-go/internal/domain/entity"
)

type ProductRepositoryImpl struct {
    db *Database
}

func NewProductRepository(db *Database) *ProductRepositoryImpl {
    return &ProductRepositoryImpl{db: db}
}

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

func (r *ProductRepositoryImpl) GetByID(ctx context.Context, id int64) (*entity.Product, error) {
    query := `
        SELECT id, name, description, price, stock, category_id, created_at, updated_at
        FROM products
        WHERE id = ?
    `

    product := &entity.Product{}
    err := r.db.DB.QueryRowContext(ctx, query, id).Scan(
        &product.ID,
        &product.Name,
        &product.Description,
        &product.Price,
        &product.Stock,
        &product.CategoryID,
        &product.CreatedAt,
        &product.UpdatedAt,
    )

    if err == sql.ErrNoRows {
        return nil, fmt.Errorf("product not found")
    }
    if err != nil {
        return nil, fmt.Errorf("failed to get product: %w", err)
    }

    return product, nil
}

func (r *ProductRepositoryImpl) List(ctx context.Context, limit, offset int) ([]*entity.Product, error) {
    query := `
        SELECT id, name, description, price, stock, category_id, created_at, updated_at
        FROM products
        ORDER BY id DESC
        LIMIT ? OFFSET ?
    `

    rows, err := r.db.DB.QueryContext(ctx, query, limit, offset)
    if err != nil {
        return nil, fmt.Errorf("failed to list products: %w", err)
    }
    defer rows.Close()

    products := make([]*entity.Product, 0)
    for rows.Next() {
        product := &entity.Product{}
        err := rows.Scan(
            &product.ID,
            &product.Name,
            &product.Description,
            &product.Price,
            &product.Stock,
            &product.CategoryID,
            &product.CreatedAt,
            &product.UpdatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan product: %w", err)
        }
        products = append(products, product)
    }

    return products, nil
}

func (r *ProductRepositoryImpl) Update(ctx context.Context, product *entity.Product) error {
    query := `
        UPDATE products
        SET name = ?, description = ?, price = ?, stock = ?, category_id = ?, updated_at = NOW()
        WHERE id = ?
    `

    result, err := r.db.DB.ExecContext(ctx, query,
        product.Name,
        product.Description,
        product.Price,
        product.Stock,
        product.CategoryID,
        product.ID,
    )
    if err != nil {
        return fmt.Errorf("failed to update product: %w", err)
    }

    rows, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }

    if rows == 0 {
        return fmt.Errorf("product not found")
    }

    return nil
}

func (r *ProductRepositoryImpl) Delete(ctx context.Context, id int64) error {
    query := `DELETE FROM products WHERE id = ?`

    result, err := r.db.DB.ExecContext(ctx, query, id)
    if err != nil {
        return fmt.Errorf("failed to delete product: %w", err)
    }

    rows, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }

    if rows == 0 {
        return fmt.Errorf("product not found")
    }

    return nil
}

func (r *ProductRepositoryImpl) GetByCategory(ctx context.Context, categoryID int64) ([]*entity.Product, error) {
    query := `
        SELECT id, name, description, price, stock, category_id, created_at, updated_at
        FROM products
        WHERE category_id = ?
        ORDER BY name
    `

    rows, err := r.db.DB.QueryContext(ctx, query, categoryID)
    if err != nil {
        return nil, fmt.Errorf("failed to get products by category: %w", err)
    }
    defer rows.Close()

    products := make([]*entity.Product, 0)
    for rows.Next() {
        product := &entity.Product{}
        err := rows.Scan(
            &product.ID,
            &product.Name,
            &product.Description,
            &product.Price,
            &product.Stock,
            &product.CategoryID,
            &product.CreatedAt,
            &product.UpdatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan product: %w", err)
        }
        products = append(products, product)
    }

    return products, nil
}
```

### Langkah 4: Buat Migration

```bash
# Buat migration baru
make migrate-create NAME=create_products_table
```

**File**: `migrations/000002_create_products_table.up.sql`

```sql
CREATE TABLE IF NOT EXISTS products (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    stock INT NOT NULL DEFAULT 0,
    category_id BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_category (category_id),
    INDEX idx_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

**File**: `migrations/000002_create_products_table.down.sql`

```sql
DROP TABLE IF EXISTS products;
```

---

## 2. Menambah Fitur Baru

Fitur adalah business logic yang menggunakan entity.

### Langkah 1: Buat Use Case

**File**: `internal/usecase/nama_usecase.go`

```go
// Contoh: internal/usecase/product_usecase.go
package usecase

import (
    "context"
    "fmt"
    "skyhouse-go/internal/domain/entity"
    "skyhouse-go/internal/domain/repository"
)

type ProductUsecase struct {
    productRepo repository.ProductRepository
    cacheRepo   repository.CacheRepository
}

func NewProductUsecase(
    productRepo repository.ProductRepository,
    cacheRepo repository.CacheRepository,
) *ProductUsecase {
    return &ProductUsecase{
        productRepo: productRepo,
        cacheRepo:   cacheRepo,
    }
}

func (u *ProductUsecase) CreateProduct(ctx context.Context, product *entity.Product) error {
    // Validasi
    if product.Name == "" {
        return fmt.Errorf("product name is required")
    }
    if product.Price < 0 {
        return fmt.Errorf("product price must be positive")
    }
    if product.Stock < 0 {
        return fmt.Errorf("product stock cannot be negative")
    }

    // Simpan ke database
    err := u.productRepo.Create(ctx, product)
    if err != nil {
        return fmt.Errorf("failed to create product: %w", err)
    }

    return nil
}

func (u *ProductUsecase) GetProductByID(ctx context.Context, id int64) (*entity.Product, error) {
    if id <= 0 {
        return nil, fmt.Errorf("invalid product id")
    }

    // Coba ambil dari cache dulu
    // cacheKey := fmt.Sprintf("product:%d", id)
    // cached, err := u.cacheRepo.Get(ctx, cacheKey)
    // if err == nil {
    //     // Parse dari cache
    // }

    product, err := u.productRepo.GetByID(ctx, id)
    if err != nil {
        return nil, fmt.Errorf("failed to get product: %w", err)
    }

    // Simpan ke cache
    // u.cacheRepo.Set(ctx, cacheKey, product, 5*time.Minute)

    return product, nil
}

func (u *ProductUsecase) ListProducts(ctx context.Context, limit, offset int) ([]*entity.Product, error) {
    if limit <= 0 {
        limit = 10
    }
    if offset < 0 {
        offset = 0
    }

    products, err := u.productRepo.List(ctx, limit, offset)
    if err != nil {
        return nil, fmt.Errorf("failed to list products: %w", err)
    }

    return products, nil
}

func (u *ProductUsecase) UpdateProduct(ctx context.Context, product *entity.Product) error {
    if product.ID == 0 {
        return fmt.Errorf("product id is required")
    }

    // Validasi
    if product.Name == "" {
        return fmt.Errorf("product name is required")
    }
    if product.Price < 0 {
        return fmt.Errorf("product price must be positive")
    }

    err := u.productRepo.Update(ctx, product)
    if err != nil {
        return fmt.Errorf("failed to update product: %w", err)
    }

    // Hapus cache
    // cacheKey := fmt.Sprintf("product:%d", product.ID)
    // u.cacheRepo.Delete(ctx, cacheKey)

    return nil
}

func (u *ProductUsecase) DeleteProduct(ctx context.Context, id int64) error {
    if id <= 0 {
        return fmt.Errorf("invalid product id")
    }

    err := u.productRepo.Delete(ctx, id)
    if err != nil {
        return fmt.Errorf("failed to delete product: %w", err)
    }

    // Hapus cache
    // cacheKey := fmt.Sprintf("product:%d", id)
    // u.cacheRepo.Delete(ctx, cacheKey)

    return nil
}

func (u *ProductUsecase) GetProductsByCategory(ctx context.Context, categoryID int64) ([]*entity.Product, error) {
    if categoryID <= 0 {
        return nil, fmt.Errorf("invalid category id")
    }

    products, err := u.productRepo.GetByCategory(ctx, categoryID)
    if err != nil {
        return nil, fmt.Errorf("failed to get products by category: %w", err)
    }

    return products, nil
}

// Business logic tambahan
func (u *ProductUsecase) DecreaseStock(ctx context.Context, productID int64, quantity int) error {
    if quantity <= 0 {
        return fmt.Errorf("quantity must be positive")
    }

    product, err := u.productRepo.GetByID(ctx, productID)
    if err != nil {
        return err
    }

    if product.Stock < quantity {
        return fmt.Errorf("insufficient stock")
    }

    product.Stock -= quantity

    return u.productRepo.Update(ctx, product)
}
```

---

## 3. Menambah Endpoint Baru

### Langkah 1: Buat Handler

**File**: `internal/delivery/http/handler/nama_handler.go`

```go
// Contoh: internal/delivery/http/handler/product_handler.go
package handler

import (
    "net/http"
    "skyhouse-go/internal/domain/entity"
    "skyhouse-go/internal/usecase"
    "skyhouse-go/pkg/response"
    "skyhouse-go/pkg/validator"
    "strconv"

    "github.com/gorilla/mux"
)

type ProductHandler struct {
    productUsecase *usecase.ProductUsecase
}

func NewProductHandler(productUsecase *usecase.ProductUsecase) *ProductHandler {
    return &ProductHandler{
        productUsecase: productUsecase,
    }
}

type CreateProductRequest struct {
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
    Stock       int     `json:"stock"`
    CategoryID  int64   `json:"category_id"`
}

type UpdateProductRequest struct {
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
    Stock       int     `json:"stock"`
    CategoryID  int64   `json:"category_id"`
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req CreateProductRequest
    if err := validator.DecodeJSON(r, &req); err != nil {
        response.Error(w, http.StatusBadRequest, err.Error())
        return
    }

    product := &entity.Product{
        Name:        req.Name,
        Description: req.Description,
        Price:       req.Price,
        Stock:       req.Stock,
        CategoryID:  req.CategoryID,
    }

    err := h.productUsecase.CreateProduct(r.Context(), product)
    if err != nil {
        response.Error(w, http.StatusBadRequest, err.Error())
        return
    }

    response.Success(w, http.StatusCreated, "product created successfully", product)
}

func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.ParseInt(vars["id"], 10, 64)
    if err != nil {
        response.Error(w, http.StatusBadRequest, "invalid product id")
        return
    }

    product, err := h.productUsecase.GetProductByID(r.Context(), id)
    if err != nil {
        response.Error(w, http.StatusNotFound, err.Error())
        return
    }

    response.Success(w, http.StatusOK, "product retrieved successfully", product)
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
    limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
    offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

    if limit == 0 {
        limit = 10
    }

    products, err := h.productUsecase.ListProducts(r.Context(), limit, offset)
    if err != nil {
        response.Error(w, http.StatusInternalServerError, err.Error())
        return
    }

    response.Success(w, http.StatusOK, "products retrieved successfully", products)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.ParseInt(vars["id"], 10, 64)
    if err != nil {
        response.Error(w, http.StatusBadRequest, "invalid product id")
        return
    }

    var req UpdateProductRequest
    if err := validator.DecodeJSON(r, &req); err != nil {
        response.Error(w, http.StatusBadRequest, err.Error())
        return
    }

    product := &entity.Product{
        ID:          id,
        Name:        req.Name,
        Description: req.Description,
        Price:       req.Price,
        Stock:       req.Stock,
        CategoryID:  req.CategoryID,
    }

    err = h.productUsecase.UpdateProduct(r.Context(), product)
    if err != nil {
        response.Error(w, http.StatusBadRequest, err.Error())
        return
    }

    response.Success(w, http.StatusOK, "product updated successfully", product)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.ParseInt(vars["id"], 10, 64)
    if err != nil {
        response.Error(w, http.StatusBadRequest, "invalid product id")
        return
    }

    err = h.productUsecase.DeleteProduct(r.Context(), id)
    if err != nil {
        response.Error(w, http.StatusBadRequest, err.Error())
        return
    }

    response.Success(w, http.StatusOK, "product deleted successfully", nil)
}

func (h *ProductHandler) GetByCategory(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    categoryID, err := strconv.ParseInt(vars["category_id"], 10, 64)
    if err != nil {
        response.Error(w, http.StatusBadRequest, "invalid category id")
        return
    }

    products, err := h.productUsecase.GetProductsByCategory(r.Context(), categoryID)
    if err != nil {
        response.Error(w, http.StatusInternalServerError, err.Error())
        return
    }

    response.Success(w, http.StatusOK, "products retrieved successfully", products)
}
```

### Langkah 2: Tambahkan Route

**File**: `internal/delivery/http/router.go`

```go
package http

import (
    "skyhouse-go/internal/delivery/http/handler"
    "skyhouse-go/internal/delivery/http/middleware"
    "skyhouse-go/pkg/jwt"

    "github.com/gorilla/mux"
)

type Router struct {
    authHandler    *handler.AuthHandler
    userHandler    *handler.UserHandler
    productHandler *handler.ProductHandler  // Tambahkan ini
    healthHandler  *handler.HealthHandler
    jwtService     *jwt.JWTService
}

func NewRouter(
    authHandler *handler.AuthHandler,
    userHandler *handler.UserHandler,
    productHandler *handler.ProductHandler,  // Tambahkan ini
    healthHandler *handler.HealthHandler,
    jwtService *jwt.JWTService,
) *Router {
    return &Router{
        authHandler:    authHandler,
        userHandler:    userHandler,
        productHandler: productHandler,  // Tambahkan ini
        healthHandler:  healthHandler,
        jwtService:     jwtService,
    }
}

func (rt *Router) Setup() *mux.Router {
    r := mux.NewRouter()

    // Global middleware
    r.Use(middleware.Recovery)
    r.Use(middleware.CORS)
    r.Use(middleware.Logger)

    // Health check
    r.HandleFunc("/health", rt.healthHandler.Check).Methods("GET")

    // API v1
    api := r.PathPrefix("/api/v1").Subrouter()

    // Auth routes (public)
    auth := api.PathPrefix("/auth").Subrouter()
    auth.HandleFunc("/register", rt.authHandler.Register).Methods("POST")
    auth.HandleFunc("/login", rt.authHandler.Login).Methods("POST")

    // User routes (protected)
    users := api.PathPrefix("/users").Subrouter()
    users.Use(middleware.Auth(rt.jwtService))
    users.HandleFunc("", rt.userHandler.ListUsers).Methods("GET")
    users.HandleFunc("/{id}", rt.userHandler.GetUser).Methods("GET")
    users.HandleFunc("/{id}", rt.userHandler.UpdateUser).Methods("PUT")
    users.HandleFunc("/{id}", rt.userHandler.DeleteUser).Methods("DELETE")

    // Product routes (protected) - TAMBAHKAN INI
    products := api.PathPrefix("/products").Subrouter()
    products.Use(middleware.Auth(rt.jwtService))
    products.HandleFunc("", rt.productHandler.List).Methods("GET")
    products.HandleFunc("", rt.productHandler.Create).Methods("POST")
    products.HandleFunc("/{id}", rt.productHandler.GetByID).Methods("GET")
    products.HandleFunc("/{id}", rt.productHandler.Update).Methods("PUT")
    products.HandleFunc("/{id}", rt.productHandler.Delete).Methods("DELETE")
    products.HandleFunc("/category/{category_id}", rt.productHandler.GetByCategory).Methods("GET")

    return r
}
```

### Langkah 3: Wire Up di Main

**File**: `cmd/api/main.go`

```go
package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "skyhouse-go/internal/config"
    httpDelivery "skyhouse-go/internal/delivery/http"
    "skyhouse-go/internal/delivery/http/handler"
    "skyhouse-go/internal/infrastructure/mysql"
    "skyhouse-go/internal/infrastructure/rabbitmq"
    "skyhouse-go/internal/infrastructure/redis"
    "skyhouse-go/internal/usecase"
    "skyhouse-go/pkg/jwt"
)

func main() {
    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    log.Println("Starting application...")

    // Initialize MySQL
    db, err := mysql.NewDatabase(cfg.Database.GetDSN())
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }
    defer db.Close()
    log.Println("Connected to MySQL")

    // Initialize Redis
    cache, err := redis.NewCache(cfg.Redis.GetAddr(), cfg.Redis.Password)
    if err != nil {
        log.Fatalf("Failed to connect to Redis: %v", err)
    }
    defer cache.Close()
    log.Println("Connected to Redis")

    // Initialize RabbitMQ
    rmq, err := rabbitmq.NewRabbitMQ(cfg.RabbitMQ.GetURL())
    if err != nil {
        log.Fatalf("Failed to connect to RabbitMQ: %v", err)
    }
    defer rmq.Close()
    log.Println("Connected to RabbitMQ")

    // Initialize JWT service
    jwtService := jwt.NewJWTService(cfg.JWT.Secret, cfg.JWT.Expiration)

    // Initialize repositories
    userRepo := mysql.NewUserRepository(db)
    productRepo := mysql.NewProductRepository(db)  // TAMBAHKAN INI
    cacheRepo := redis.NewCacheRepository(cache)

    // Initialize usecases
    authUsecase := usecase.NewAuthUsecase(userRepo, jwtService)
    userUsecase := usecase.NewUserUsecase(userRepo)
    productUsecase := usecase.NewProductUsecase(productRepo, cacheRepo)  // TAMBAHKAN INI

    // Initialize handlers
    authHandler := handler.NewAuthHandler(authUsecase)
    userHandler := handler.NewUserHandler(userUsecase)
    productHandler := handler.NewProductHandler(productUsecase)  // TAMBAHKAN INI
    healthHandler := handler.NewHealthHandler(db, cache, rmq)

    // Setup router
    router := httpDelivery.NewRouter(
        authHandler,
        userHandler,
        productHandler,  // TAMBAHKAN INI
        healthHandler,
        jwtService,
    )
    r := router.Setup()

    // Setup HTTP server
    srv := &http.Server{
        Addr:         ":" + cfg.Server.Port,
        Handler:      r,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Start server in a goroutine
    go func() {
        log.Printf("Server is running on port %s", cfg.Server.Port)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Failed to start server: %v", err)
        }
    }()

    // Graceful shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
    <-quit

    log.Println("Shutting down server...")

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        log.Printf("Server forced to shutdown: %v", err)
    }

    if err := db.Close(); err != nil {
        log.Printf("Failed to close database: %v", err)
    }

    if err := cache.Close(); err != nil {
        log.Printf("Failed to close Redis: %v", err)
    }

    if err := rmq.Close(); err != nil {
        log.Printf("Failed to close RabbitMQ: %v", err)
    }

    log.Println("Server stopped gracefully")
}
```

---

## 4. Contoh Kasus Lengkap

### Contoh: Sistem Order dengan Relasi

#### 1. Entity Order

```go
// internal/domain/entity/order.go
package entity

import "time"

type Order struct {
    ID         int64       `json:"id"`
    UserID     int64       `json:"user_id"`
    TotalPrice float64     `json:"total_price"`
    Status     string      `json:"status"` // pending, paid, shipped, completed
    Items      []OrderItem `json:"items,omitempty"`
    CreatedAt  time.Time   `json:"created_at"`
    UpdatedAt  time.Time   `json:"updated_at"`
}

type OrderItem struct {
    ID        int64   `json:"id"`
    OrderID   int64   `json:"order_id"`
    ProductID int64   `json:"product_id"`
    Quantity  int     `json:"quantity"`
    Price     float64 `json:"price"`
}
```

#### 2. Repository Interface

```go
// internal/domain/repository/order_repository.go
package repository

import (
    "context"
    "skyhouse-go/internal/domain/entity"
)

type OrderRepository interface {
    Create(ctx context.Context, order *entity.Order) error
    GetByID(ctx context.Context, id int64) (*entity.Order, error)
    GetByUserID(ctx context.Context, userID int64) ([]*entity.Order, error)
    UpdateStatus(ctx context.Context, orderID int64, status string) error

    // Order items
    AddItems(ctx context.Context, orderID int64, items []entity.OrderItem) error
    GetItems(ctx context.Context, orderID int64) ([]entity.OrderItem, error)
}
```

#### 3. Use Case dengan Business Logic

```go
// internal/usecase/order_usecase.go
package usecase

import (
    "context"
    "fmt"
    "skyhouse-go/internal/domain/entity"
    "skyhouse-go/internal/domain/repository"
)

type OrderUsecase struct {
    orderRepo   repository.OrderRepository
    productRepo repository.ProductRepository
    userRepo    repository.UserRepository
}

func NewOrderUsecase(
    orderRepo repository.OrderRepository,
    productRepo repository.ProductRepository,
    userRepo repository.UserRepository,
) *OrderUsecase {
    return &OrderUsecase{
        orderRepo:   orderRepo,
        productRepo: productRepo,
        userRepo:    userRepo,
    }
}

func (u *OrderUsecase) CreateOrder(ctx context.Context, userID int64, items []entity.OrderItem) (*entity.Order, error) {
    // Validasi user exists
    _, err := u.userRepo.GetByID(ctx, userID)
    if err != nil {
        return nil, fmt.Errorf("user not found")
    }

    // Validasi items
    if len(items) == 0 {
        return nil, fmt.Errorf("order must have at least one item")
    }

    var totalPrice float64

    // Validasi setiap item dan hitung total
    for i, item := range items {
        if item.Quantity <= 0 {
            return nil, fmt.Errorf("invalid quantity for item %d", i+1)
        }

        // Get product info
        product, err := u.productRepo.GetByID(ctx, item.ProductID)
        if err != nil {
            return nil, fmt.Errorf("product %d not found", item.ProductID)
        }

        // Check stock
        if product.Stock < item.Quantity {
            return nil, fmt.Errorf("insufficient stock for product %s", product.Name)
        }

        // Set price dari product
        items[i].Price = product.Price
        totalPrice += product.Price * float64(item.Quantity)

        // Kurangi stock
        err = u.productRepo.Update(ctx, &entity.Product{
            ID:    product.ID,
            Name:  product.Name,
            Stock: product.Stock - item.Quantity,
            Price: product.Price,
        })
        if err != nil {
            return nil, fmt.Errorf("failed to update stock: %w", err)
        }
    }

    // Create order
    order := &entity.Order{
        UserID:     userID,
        TotalPrice: totalPrice,
        Status:     "pending",
    }

    err = u.orderRepo.Create(ctx, order)
    if err != nil {
        return nil, fmt.Errorf("failed to create order: %w", err)
    }

    // Add items
    for i := range items {
        items[i].OrderID = order.ID
    }

    err = u.orderRepo.AddItems(ctx, order.ID, items)
    if err != nil {
        return nil, fmt.Errorf("failed to add order items: %w", err)
    }

    order.Items = items

    return order, nil
}

func (u *OrderUsecase) GetOrderByID(ctx context.Context, orderID int64) (*entity.Order, error) {
    order, err := u.orderRepo.GetByID(ctx, orderID)
    if err != nil {
        return nil, err
    }

    // Load items
    items, err := u.orderRepo.GetItems(ctx, orderID)
    if err != nil {
        return nil, err
    }

    order.Items = items

    return order, nil
}

func (u *OrderUsecase) GetUserOrders(ctx context.Context, userID int64) ([]*entity.Order, error) {
    orders, err := u.orderRepo.GetByUserID(ctx, userID)
    if err != nil {
        return nil, err
    }

    // Load items untuk setiap order
    for _, order := range orders {
        items, err := u.orderRepo.GetItems(ctx, order.ID)
        if err != nil {
            continue // Skip jika error
        }
        order.Items = items
    }

    return orders, nil
}

func (u *OrderUsecase) UpdateOrderStatus(ctx context.Context, orderID int64, status string) error {
    // Validasi status
    validStatuses := map[string]bool{
        "pending":   true,
        "paid":      true,
        "shipped":   true,
        "completed": true,
        "cancelled": true,
    }

    if !validStatuses[status] {
        return fmt.Errorf("invalid order status")
    }

    return u.orderRepo.UpdateStatus(ctx, orderID, status)
}
```

---

## 5. Best Practices

### 1. Struktur Kode
- ✅ Ikuti Clean Architecture: Domain → Use Case → Delivery → Infrastructure
- ✅ Satu file untuk satu responsibility
- ✅ Interface di domain layer, implementasi di infrastructure layer

### 2. Error Handling
```go
// ❌ Jangan seperti ini
func (u *UserUsecase) GetUser(id int64) *User {
    user, _ := u.repo.GetByID(id)
    return user
}

// ✅ Lakukan seperti ini
func (u *UserUsecase) GetUser(ctx context.Context, id int64) (*entity.User, error) {
    if id <= 0 {
        return nil, fmt.Errorf("invalid user id")
    }

    user, err := u.repo.GetByID(ctx, id)
    if err != nil {
        return nil, fmt.Errorf("failed to get user: %w", err)
    }

    return user, nil
}
```

### 3. Context
```go
// ✅ Selalu gunakan context
func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()  // Ambil dari request
    product, err := h.usecase.GetProduct(ctx, id)
    // ...
}
```

### 4. Validasi
```go
// ✅ Validasi di use case layer
func (u *ProductUsecase) CreateProduct(ctx context.Context, product *entity.Product) error {
    // Validasi input
    if product.Name == "" {
        return fmt.Errorf("product name is required")
    }
    if product.Price < 0 {
        return fmt.Errorf("price must be positive")
    }

    // Business logic
    return u.repo.Create(ctx, product)
}
```

### 5. Response Format
```go
// ✅ Gunakan helper response
response.Success(w, http.StatusOK, "success message", data)
response.Error(w, http.StatusBadRequest, "error message")
```

### 6. Database Transaction
```go
// Untuk operasi yang butuh transaction, tambahkan di repository:
func (r *OrderRepositoryImpl) CreateWithTransaction(ctx context.Context, order *entity.Order) error {
    tx, err := r.db.DB.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // Insert order
    result, err := tx.ExecContext(ctx, "INSERT INTO orders ...")
    if err != nil {
        return err
    }

    orderID, _ := result.LastInsertId()

    // Insert items
    for _, item := range order.Items {
        _, err := tx.ExecContext(ctx, "INSERT INTO order_items ...", orderID, item)
        if err != nil {
            return err
        }
    }

    return tx.Commit()
}
```

### 7. Caching
```go
// ✅ Gunakan cache di use case
func (u *ProductUsecase) GetProduct(ctx context.Context, id int64) (*entity.Product, error) {
    cacheKey := fmt.Sprintf("product:%d", id)

    // Coba dari cache
    cached, err := u.cacheRepo.Get(ctx, cacheKey)
    if err == nil {
        // Parse dan return dari cache
        // var product entity.Product
        // json.Unmarshal([]byte(cached), &product)
        // return &product, nil
    }

    // Ambil dari database
    product, err := u.productRepo.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // Simpan ke cache
    // data, _ := json.Marshal(product)
    // u.cacheRepo.Set(ctx, cacheKey, string(data), 5*time.Minute)

    return product, nil
}
```

### 8. Testing
```go
// ✅ Buat test untuk use case
func TestProductUsecase_CreateProduct(t *testing.T) {
    // Mock repository
    mockRepo := &MockProductRepository{}
    usecase := NewProductUsecase(mockRepo)

    product := &entity.Product{
        Name:  "Test Product",
        Price: 100,
    }

    err := usecase.CreateProduct(context.Background(), product)
    if err != nil {
        t.Errorf("expected no error, got %v", err)
    }
}
```

---

## Checklist untuk Fitur Baru

- [ ] Buat entity di `internal/domain/entity/`
- [ ] Buat repository interface di `internal/domain/repository/`
- [ ] Implementasi repository di `internal/infrastructure/mysql/`
- [ ] Buat migration (up & down) di `migrations/`
- [ ] Run migration
- [ ] Buat use case di `internal/usecase/`
- [ ] Buat handler di `internal/delivery/http/handler/`
- [ ] Tambahkan route di `internal/delivery/http/router.go`
- [ ] Wire up di `cmd/api/main.go`
- [ ] Test API dengan curl atau Postman
- [ ] (Opsional) Tambahkan unit test
- [ ] (Opsional) Update dokumentasi

---

## Tips Debugging

```bash
# Lihat log API
docker logs -f skyhouse-api

# Lihat log database
docker logs -f skyhouse-mysql

# Masuk ke database
docker exec -it skyhouse-mysql mysql -uroot -psecret skyhouse

# Cek tabel
SHOW TABLES;
DESCRIBE products;
SELECT * FROM products;

# Test endpoint
curl -X POST http://localhost:8080/api/v1/products \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","price":100,"stock":10}'
```

---

Selamat mengembangkan! 🚀
