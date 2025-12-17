package http

import (
	"skyhouse-go/internal/delivery/http/handler"
	"skyhouse-go/internal/delivery/http/middleware"
	"skyhouse-go/pkg/jwt"

	"github.com/gorilla/mux"
)

type Router struct {
	authHandler   *handler.AuthHandler
	userHandler   *handler.UserHandler
	healthHandler *handler.HealthHandler
	jwtService    *jwt.JWTService
}

func NewRouter(
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	healthHandler *handler.HealthHandler,
	jwtService *jwt.JWTService,
) *Router {
	return &Router{
		authHandler:   authHandler,
		userHandler:   userHandler,
		healthHandler: healthHandler,
		jwtService:    jwtService,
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

	return r
}
