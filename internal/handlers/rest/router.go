package rest

import (
	"github.com/fusic/skill-api/internal/config"
	"github.com/labstack/echo/v4"
)

type HttpServer struct {
	config      *config.AppConfig
	server      *echo.Echo
	loanHandler LoanHandler
}

func NewHttpServer(
	cfg *config.AppConfig,
	server *echo.Echo,
	loanHandler LoanHandler,
	validator *CustomValidator,
) *HttpServer {
	h := &HttpServer{
		config:      cfg,
		server:      server,
		loanHandler: loanHandler,
	}
	h.server.Validator = validator
	h.InitRoutes()
	return h
}

func (h *HttpServer) InitRoutes() {
	e := h.server
	
	e.GET("/health", NewHealthCheckHandler().HealthCheck)

	v1 := e.Group("/api/v1")
	v1.POST("/loans", h.loanHandler.Apply)
	v1.GET("/loans/:applicationId", h.loanHandler.GetByID)
	v1.GET("/loans", h.loanHandler.GetAll)
}

func (h *HttpServer) Start(address string) error {
	return h.server.Start(address)
}

func (h *HttpServer) Server() *echo.Echo {
	return h.server
}
