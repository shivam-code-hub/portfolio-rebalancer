package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"portfolio-rebalancer/internal/auth"
	"portfolio-rebalancer/internal/config"
	"portfolio-rebalancer/internal/controller"
	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/middleware"
	"portfolio-rebalancer/internal/model"
	"portfolio-rebalancer/internal/queue"
	"portfolio-rebalancer/internal/repository"
	"portfolio-rebalancer/internal/service"
)

type rebalanceProcessorAdapter struct {
	svc service.RebalanceService
}

func (a rebalanceProcessorAdapter) ProcessRebalance(
	ctx context.Context,
	userID string,
	requestID string,
	newAllocation model.AllocationMap,
) error {
	_, err := a.svc.ProcessRebalance(ctx, userID, requestID, newAllocation)
	return err
}

func (a rebalanceProcessorAdapter) GetJobByRequestID(
	ctx context.Context,
	requestID string,
) (*dto.RebalanceJobResponse, error) {
	return a.svc.GetJobByRequestID(ctx, requestID)
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := config.RunMigrations(cfg.PostgresDSN()); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	dbPool, err := pgxpool.New(ctx, cfg.PostgresDSN())
	if err != nil {
		log.Fatalf("failed to create postgres pool: %v", err)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		log.Fatalf("failed to ping postgres: %v", err)
	}

	db := repository.NewDBTX(dbPool)

	userRepo := repository.NewUserRepository(db)
	portfolioRepo := repository.NewPortfolioRepository(db)
	rebalanceRepo := repository.NewRebalanceRepository(db)

	passwordManager := auth.NewBcryptPasswordManager()
	jwtManager := auth.NewJWTManager(cfg.JWTSecret)

	var natsClient *queue.NATSClient
	var rebalancePublisher queue.RebalancePublisher

	if cfg.EnableAsyncRebalance {
		natsClient, err = queue.NewNATSClient(
			cfg.NATSURL,
			cfg.NATSStreamName,
			cfg.NATSRebalanceSubject,
			cfg.NATSRebalanceConsumer,
			cfg.NATSStreamReplicas,
		)
		if err != nil {
			log.Fatalf("failed to connect to nats: %v", err)
		}
		defer natsClient.Close()

		if err := natsClient.EnsureStream(ctx); err != nil {
			log.Fatalf("failed to ensure nats stream: %v", err)
		}

		rebalancePublisher = queue.NewRebalancePublisher(natsClient)
	}

	authService := service.NewAuthService(
		userRepo,
		passwordManager,
		jwtManager,
		time.Duration(cfg.JWTAccessTokenTTLMinutes)*time.Minute,
	)

	portfolioService := service.NewPortfolioService(userRepo, portfolioRepo)
	rebalanceService := service.NewRebalanceService(portfolioRepo, rebalanceRepo, rebalancePublisher)

	authController := controller.NewAuthController(authService)
	portfolioController := controller.NewPortfolioController(portfolioService)
	rebalanceController := controller.NewRebalanceController(rebalanceService)

	router := setupRouter(
		jwtManager,
		authController,
		portfolioController,
		rebalanceController,
	)

	if cfg.EnableAsyncRebalance && natsClient != nil {
		worker := queue.NewRebalanceWorker(natsClient, rebalanceProcessorAdapter{svc: rebalanceService})
		if err := worker.Start(ctx); err != nil {
			log.Fatalf("failed to start rebalance worker: %v", err)
		}
	}

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("starting %s on port %s", cfg.AppName, cfg.AppPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	waitForShutdown(server, cancel)
}

func setupRouter(
	jwtManager auth.JWTManager,
	authController *controller.AuthController,
	portfolioController *controller.PortfolioController,
	rebalanceController *controller.RebalanceController,
) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "service is healthy",
		})
	})

	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/signup", authController.Signup)
		authRoutes.POST("/login", authController.Login)
	}

	protected := router.Group("/")
	protected.Use(middleware.JWTAuthMiddleware(jwtManager))
	{
		protected.POST("/portfolio", portfolioController.CreatePortfolio)
		protected.GET("/portfolio/:userId", portfolioController.GetPortfolioByUserID)

		protected.POST("/rebalance", rebalanceController.Rebalance)
		protected.POST("/rebalance/async", rebalanceController.CreateAsyncJob)
		protected.GET("/rebalance/:userId/transactions", rebalanceController.GetTransactionsByUserID)
		protected.GET("/jobs/:requestId", rebalanceController.GetJobByRequestID)
	}

	return router
}

func waitForShutdown(server *http.Server, cancel context.CancelFunc) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Println("shutdown signal received")

	// cancel root context
	cancel()

	ctx, ctxCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer ctxCancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}

	log.Println("server exited gracefully")
}
