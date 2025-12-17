package handler

import (
	"context"
	"net/http"
	"skyhouse-go/internal/infrastructure/mysql"
	"skyhouse-go/internal/infrastructure/rabbitmq"
	"skyhouse-go/internal/infrastructure/redis"
	"skyhouse-go/pkg/response"
	"time"
)

type HealthHandler struct {
	db  *mysql.Database
	rdb *redis.Cache
	rmq *rabbitmq.RabbitMQ
}

func NewHealthHandler(db *mysql.Database, rdb *redis.Cache, rmq *rabbitmq.RabbitMQ) *HealthHandler {
	return &HealthHandler{
		db:  db,
		rdb: rdb,
		rmq: rmq,
	}
}

type HealthStatus struct {
	Status   string            `json:"status"`
	Services map[string]string `json:"services"`
}

func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	services := make(map[string]string)

	// Check database
	if err := h.db.Ping(); err != nil {
		services["database"] = "unhealthy"
	} else {
		services["database"] = "healthy"
	}

	// Check Redis
	if err := h.rdb.Ping(ctx); err != nil {
		services["redis"] = "unhealthy"
	} else {
		services["redis"] = "healthy"
	}

	// Check RabbitMQ
	if err := h.rmq.Ping(); err != nil {
		services["rabbitmq"] = "unhealthy"
	} else {
		services["rabbitmq"] = "healthy"
	}

	status := "healthy"
	for _, v := range services {
		if v == "unhealthy" {
			status = "unhealthy"
			break
		}
	}

	healthStatus := HealthStatus{
		Status:   status,
		Services: services,
	}

	if status == "unhealthy" {
		response.JSON(w, http.StatusServiceUnavailable, healthStatus)
		return
	}

	response.JSON(w, http.StatusOK, healthStatus)
}
