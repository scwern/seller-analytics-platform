package main

import (
	"errors"
	"github.com/learning/seller-analytics-platform/internal/analytics"
	"github.com/learning/seller-analytics-platform/internal/platform/app"
	"github.com/learning/seller-analytics-platform/internal/platform/config"
	"github.com/learning/seller-analytics-platform/internal/platform/database"
	"github.com/learning/seller-analytics-platform/internal/platform/httpx"
	"github.com/learning/seller-analytics-platform/internal/platform/observability"
	"github.com/learning/seller-analytics-platform/internal/platform/server"
	"github.com/prometheus/client_golang/prometheus"
	"log"
	"net/http"
)

func main() {
	ctx, cancel := app.Context()
	defer cancel()
	logger := app.Logger()
	cfg, err := config.Load("ANALYTICS_HTTP_ADDR")
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Open(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	metrics := observability.New(prometheus.DefaultRegisterer)
	repo := analytics.NewPostgresRepository(db)
	svc := analytics.NewService(repo)
	handler := analytics.NewHTTPHandler(svc)
	consumer := analytics.NewConsumer(cfg.KafkaBrokers, cfg.ConsumerGroup, repo, logger, metrics)
	defer consumer.Close()
	go func() {
		if err := consumer.Run(ctx); err != nil && !errors.Is(err, ctx.Err()) {
			logger.Error("consumer stopped", "error", err)
			cancel()
		}
	}()
	mux := app.BaseMux(db, metrics, logger)
	mux.HandleFunc("GET /api/v1/sellers/{sellerID}/analytics/summary", handler.Summary)
	mux.HandleFunc("GET /api/v1/sellers/{sellerID}/analytics/sales", handler.Sales)
	mux.HandleFunc("GET /api/v1/sellers/{sellerID}/stocks", handler.Stocks)
	wrapped := httpx.CORS("http://localhost:8083")(httpx.Middleware(logger, metrics.HTTPDuration, metrics.HTTPErrors)(mux))
	if err := server.Run(ctx, logger, &http.Server{Addr: cfg.HTTPAddr, Handler: wrapped, ReadHeaderTimeout: 5e9}); err != nil {
		log.Fatal(err)
	}
}
