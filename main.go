package main

import (
	"context"
	"go-concurrent-mail/database"
	"go-concurrent-mail/handler"
	"go-concurrent-mail/redis"
	"go-concurrent-mail/repository"
	"go-concurrent-mail/service"
	"go-concurrent-mail/worker"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/contrib/otelfiber"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	// ---- 1. Context for Graceful Shutdown ----
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ---- Load .env file ----
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using defaults")
	}

	// ---- Logger ----
	logger := NewLogger()

	// ---- Database ----
	database.InitDB()

	// ---- Dependency Injection (Three-tier) ----
	userRepo := repository.NewUserRepository(database.DB)
	userSvc := service.NewUserService(userRepo, database.DB)
	userHandler := handler.NewUserHandler(userSvc)

	mailRepo := repository.NewMailLogRepository(database.DB)
	mailSvc := service.NewMailService(mailRepo)

	// ---- Redis Client ----
	rdb := redis.InitRedis()

	// ---- Worker Manager ----
	workerManager := worker.NewWorkerManager(rdb, mailRepo)
	workerManager.StartWorkers(ctx) // Pass cancellable context

	mailHandler := handler.NewMailHandler(mailSvc, workerManager)

	// ---- Tracer ----
	shutdownTracer := InitTracer()
	defer shutdownTracer(context.Background())

	// ---- Fiber ----
	app := fiber.New()

	// ---- Middlewares (ORDER MATTERS) ----
	app.Use(RecoveryMiddleware(logger))
	app.Use(otelfiber.Middleware(
		otelfiber.WithServerName("fiber-logger"),
	))
	app.Use(RequestIDMiddleware())
	app.Use(LoggerMiddleware(logger))

	// ---- Routes ----
	SetupRoutes(app, logger, userHandler, mailHandler)

	// ---- Server Startup in Goroutine ----
	go func() {
		logger.Info("server starting on :8080")
		if err := app.Listen(":8080"); err != nil {
			logger.Fatal(err)
		}
	}()

	// ---- Graceful Shutdown Listen ----
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit // Block until signal received
	logger.Info("Shutting down server...")

	// 1. Cancel context to stop workers
	cancel()

	// 2. Wait for workers to finish
	logger.Info("Waiting for workers to finish...")
	workerManager.Wait()
	logger.Info("Workers stopped.")

	// 3. Stop Fiber App
	if err := app.Shutdown(); err != nil {
		logger.Error("Fiber shutdown error: ", err)
	}

	logger.Info("Server exited properly")
}
