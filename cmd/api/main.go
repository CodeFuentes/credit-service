package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	_ "net/http/pprof"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"

	"github.com/go-chi/chi/v5"

	"github.com/codefuentes/credit-service/internal/events"
	"github.com/codefuentes/credit-service/internal/handler"
	"github.com/codefuentes/credit-service/internal/middleware"
	"github.com/codefuentes/credit-service/internal/observability"
	"github.com/codefuentes/credit-service/internal/repository"
	"github.com/codefuentes/credit-service/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	db, err := sql.Open("postgres", envOrDefault("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/creditdb?sslmode=disable"))
	if err != nil {
		logger.Error("failed to open db", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		logger.Error("failed to ping db", "error", err)
		os.Exit(1)
	}

	redisClient := redis.NewClient(&redis.Options{Addr: envOrDefault("REDIS_ADDR", "localhost:6379")})
	if err := redisClient.Ping(ctx).Err(); err != nil {
		logger.Warn("failed to ping redis", "error", err)
	}

	metrics := observability.NewMetrics()
	clientRepo := repository.NewCachedClientRepository(repository.NewPostgresClientRepository(db), redisClient, 2*time.Minute, logger)
	bankRepo := repository.NewPostgresBankRepository(db)
	creditRepo := repository.NewPostgresCreditRepository(db)
	publisher := events.NewLogPublisher(logger)
	clientService := service.NewClientService(clientRepo)
	bankService := service.NewBankService(bankRepo)
	creditService := service.NewCreditService(clientRepo, bankRepo, creditRepo, publisher, metrics)
	clientHandler := handler.NewClientHandler(clientService, logger)
	bankHandler := handler.NewBankHandler(bankService, logger)
	creditHandler := handler.NewCreditHandler(creditService, logger)

	r := chi.NewRouter()
	r.Use(middleware.RequestLogging(logger))
	r.Use(middleware.Metrics(metrics))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			http.Error(w, "db unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	r.Get("/metrics", metrics.Handler)

	r.Post("/clients", clientHandler.CreateClient)
	r.Get("/clients/{id}", clientHandler.GetClient)
	r.Post("/banks", bankHandler.CreateBank)
	r.Get("/banks/{id}", bankHandler.GetBank)
	r.Post("/credits", creditHandler.CreateCredit)
	r.Get("/credits/{id}", creditHandler.GetCredit)

	r.Post("/credits/evaluate", creditHandler.Evaluate)

	go func() {
		pprofAddr := envOrDefault("PPROF_ADDR", ":6060")
		logger.Info("pprof server started", "addr", pprofAddr)
		if err := http.ListenAndServe(pprofAddr, nil); err != nil {
			logger.Error("pprof server failed", "error", err)
		}
	}()

	addr := envOrDefault("HTTP_ADDR", ":8080")
	logger.Info("server running", "addr", addr)
	if err := http.ListenAndServe(addr, r); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func envOrDefault(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}
