package main

import (
	"github.com/learning/seller-analytics-platform/internal/platform/app"
	"github.com/learning/seller-analytics-platform/internal/platform/config"
	"github.com/learning/seller-analytics-platform/internal/platform/database"
	"github.com/learning/seller-analytics-platform/internal/platform/event"
	"github.com/learning/seller-analytics-platform/internal/platform/httpx"
	"github.com/learning/seller-analytics-platform/internal/platform/messaging"
	"github.com/learning/seller-analytics-platform/internal/platform/observability"
	"github.com/learning/seller-analytics-platform/internal/platform/server"
	"github.com/learning/seller-analytics-platform/internal/stock"
	"github.com/prometheus/client_golang/prometheus"
	"log"
	"net/http"
)

func main() {
	ctx, cancel := app.Context()
	defer cancel()
	logger := app.Logger()
	cfg, err := config.Load("STOCK_HTTP_ADDR")
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Open(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	metrics := observability.New(prometheus.DefaultRegisterer)
	publisher := messaging.NewKafkaPublisher(cfg.KafkaBrokers, event.StockChanged)
	defer publisher.Close()
	svc := stock.NewService(stock.NewPostgresRepository(db), publisher)
	handler := stock.NewHTTPHandler(svc)
	mux := app.BaseMux(db, metrics, logger)
	mux.HandleFunc("PUT /api/v1/stocks", handler.Set)
	wrapped := httpx.CORS("http://localhost:8083")(httpx.Middleware(logger, metrics.HTTPDuration, metrics.HTTPErrors)(mux))
	if err := server.Run(ctx, logger, &http.Server{Addr: cfg.HTTPAddr, Handler: wrapped, ReadHeaderTimeout: 5e9}); err != nil {
		log.Fatal(err)
	}
}
