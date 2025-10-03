package main

import (
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"

	"cursor-sample/config"
	"cursor-sample/graph"
	"cursor-sample/graph/generated"
	"cursor-sample/internal/database"
	"cursor-sample/internal/logger"
	"cursor-sample/internal/repository"
	"cursor-sample/internal/usecase"
)

func main() {
	// Initialize logger
	if err := logger.Init(); err != nil {
		os.Exit(1)
	}
	defer logger.Sync()

	// Load configuration
	cfg := config.Load()

	// Create database client
	client, err := database.NewClient(database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		Database: cfg.Database.Database,
	})
	if err != nil {
		zap.L().Fatal("Failed to create database client", zap.Error(err))
	}
	defer database.Close(client)

	// Create repository
	todoRepo := repository.NewTodoRepository(client)

	// Create usecase
	todoUsecase := usecase.NewTodoUsecase(todoRepo)

	// Create Echo instance
	e := echo.New()
	e.HideBanner = true

	// Middlewares
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())
	e.Use(middleware.CORS())

	// Health check
	e.GET("/healthz", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })

	// Create GraphQL resolver with usecase
	resolver := &graph.Resolver{
		TodoUsecase: todoUsecase,
	}

	// gqlgen server
	srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{Resolvers: resolver}))
	e.Any("/graphql", func(c echo.Context) error { srv.ServeHTTP(c.Response(), c.Request()); return nil })

	// Playground UI
	play := playground.Handler("GraphQL Playground", "/graphql")
	e.GET("/playground", func(c echo.Context) error { play.ServeHTTP(c.Response(), c.Request()); return nil })

	// Start server
	zap.L().Info("Server starting", zap.String("port", cfg.Server.Port))
	if err := e.Start(cfg.Server.Port); err != nil {
		zap.L().Fatal("Server failed to start", zap.Error(err))
	}
}
