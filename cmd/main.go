package main

import (
	"context"
	"embed"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	log "github.com/sirupsen/logrus"

	"subscriptions/internal/config"
	"subscriptions/internal/handler"
	"subscriptions/internal/logger"
	"subscriptions/internal/repository"
	_ "subscriptions/docs" // сгенерированная swagger-документация
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// @title           Subscriptions Aggregator API
// @version         1.0
// @description     Сервис агрегации данных об онлайн подписках
// @host            localhost:8080
// @BasePath        /
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}
	logger.Init(cfg.LogLevel)

	// Подключение к БД
	repo, err := repository.NewRepository(cfg.DSN())
	if err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}
	defer repo.Close()

	// Запуск миграций
	if err := runMigrations(cfg.DSN()); err != nil {
		log.Fatalf("Migration error: %v", err)
	}

	// HTTP-роутер
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(loggingMiddleware())

	// Swagger
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Handlers
	h := handler.NewSubscriptionHandler(repo)
	api := router.Group("/subscriptions")
	{
		api.POST("", h.Create)
		api.GET("/:id", h.Get)
		api.GET("", h.List)
		api.PUT("/:id", h.Update)
		api.DELETE("/:id", h.Delete)
		api.GET("/cost", h.Cost)
	}

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		log.Infof("Starting server on port %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("Shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Info("Server stopped")
}

func runMigrations(dsn string) error {
	source, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("invalid migration source: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", source, dsn)
	if err != nil {
		return fmt.Errorf("migrate init error: %w", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migration up error: %w", err)
	}
	log.Info("Migrations applied successfully")
	return nil
}

func loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		c.Next()
		log.WithFields(log.Fields{
			"method":   c.Request.Method,
			"path":     path,
			"status":   c.Writer.Status(),
			"latency":  time.Since(start).String(),
			"client_ip": c.ClientIP(),
		}).Info("request")
	}
}