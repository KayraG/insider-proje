package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"

	"insider-project/internal/config"
	"insider-project/internal/handlers"
	"insider-project/internal/middleware"
	"insider-project/internal/services"
)

type Server struct {
	config             *config.Config
	logger             zerolog.Logger
	userService        *services.UserService
	transactionService *services.TransactionService
	balanceService     *services.BalanceService
	httpServer         *http.Server
}

func New(
	cfg *config.Config,
	logger zerolog.Logger,
	userService *services.UserService,
	transactionService *services.TransactionService,
	balanceService *services.BalanceService,
) *Server {
	return &Server{
		config:             cfg,
		logger:             logger,
		userService:        userService,
		transactionService: transactionService,
		balanceService:     balanceService,
	}
}

func (s *Server) Start() error {
	// Set Gin mode
	if s.config.LogLevel == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create router
	router := gin.New()

	// Add middleware
	router.Use(middleware.Logger(s.logger))
	router.Use(middleware.Recovery(s.logger))
	router.Use(middleware.CORS())
	router.Use(middleware.RateLimit())
	router.Use(middleware.PrometheusMetrics())

	// Create handlers
	authHandler := handlers.NewAuthHandler(s.userService, s.logger)
	userHandler := handlers.NewUserHandler(s.userService, s.logger)
	transactionHandler := handlers.NewTransactionHandler(s.transactionService, s.logger)
	balanceHandler := handlers.NewBalanceHandler(s.balanceService, s.logger)

	// Setup routes
	s.setupRoutes(router, authHandler, userHandler, transactionHandler, balanceHandler)

	// Create HTTP server
	s.httpServer = &http.Server{
		Addr:         ":" + s.config.Server.Port,
		Handler:      router,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
		IdleTimeout:  s.config.Server.IdleTimeout,
	}

	s.logger.Info().
		Str("port", s.config.Server.Port).
		Msg("Starting HTTP server")

	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info().Msg("Shutting down HTTP server")

	// Shutdown transaction service worker pool
	s.transactionService.Shutdown()

	return s.httpServer.Shutdown(ctx)
}

func (s *Server) setupRoutes(
	router *gin.Engine,
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	transactionHandler *handlers.TransactionHandler,
	balanceHandler *handlers.BalanceHandler,
) {
	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Authentication routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.Refresh)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(middleware.Auth(s.userService))
		{
			// User management
			users := protected.Group("/users")
			{
				users.GET("", userHandler.ListUsers)
				users.GET("/:id", userHandler.GetUser)
				users.PUT("/:id", userHandler.UpdateUser)
				users.DELETE("/:id", userHandler.DeleteUser)
			}

			// Transaction routes
			transactions := protected.Group("/transactions")
			{
				transactions.POST("/credit", transactionHandler.Credit)
				transactions.POST("/debit", transactionHandler.Debit)
				transactions.POST("/transfer", transactionHandler.Transfer)
				transactions.GET("/history", transactionHandler.GetHistory)
				transactions.GET("/:id", transactionHandler.GetTransaction)
				transactions.DELETE("/:id", transactionHandler.CancelTransaction)
			}

			// Balance routes
			balances := protected.Group("/balances")
			{
				balances.GET("/current", balanceHandler.GetCurrentBalance)
				balances.GET("/historical", balanceHandler.GetBalanceHistory)
				balances.GET("/at-time", balanceHandler.GetBalanceAtTime)
			}
		}
	}
}
