package rest

import (
	"github.com/fusic/skill-api/internal/config"
	"github.com/labstack/echo/v4"
)

type HttpServer struct {
	config *config.AppConfig
	server *echo.Echo
	loanHandler LoanHandler
	// TODO: Add handlers here, e.g. HealthCheckHandler, LoanHandler
}

func NewHttpServer(
	cfg *config.AppConfig,
	server *echo.Echo,
	loanHandler LoanHandler,
	// TODO: Dependency inject handlers here, e.g. HealthCheckHandler, LoanHandler
) *HttpServer {
	server.Validator = NewValidator()
	h := &HttpServer{
		config: cfg,
		server: server,
		loanHandler: loanHandler,
		// TODO: Initialize handlers here, e.g.: HealthCheckHandler, LoanHandler
	}
	h.InitRoutes()
	return h
}

func (h *HttpServer) InitRoutes() {
	e := h.server

	// TODO: Add routes here, e.g. health check, loan application, etc.
	e.GET("/health", NewHealthCheckHandler().HealthCheck)

	// e.Use(middleware.Recover())
	// e.Use(middleware.Logger())

	v1 := e.Group("/api/v1")
	v1.GET("/loans/:applicationId", h.loanHandler.GetByID)
	v1.POST("/loans", h.loanHandler.Apply)
	v1.GET("/loans", h.loanHandler.GetAll)
	// TODO: Add routes here, e.g. /loans
}

func (h *HttpServer) Start(address string) error {
	return h.server.Start(address)
}

func (h *HttpServer) Server() *echo.Echo {
	return h.server
}
