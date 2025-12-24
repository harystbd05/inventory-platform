package main

import (
	"context"
	"log"
	"time"

	"inventory-service/internal/config"
	dhttp "inventory-service/internal/delivery/http"
	"inventory-service/internal/messaging/kafka"
	"inventory-service/internal/repository/postgres"
	"inventory-service/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := pgx.Connect(ctx, cfg.DB.PostgresURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close(context.Background())

	repo := postgres.NewInventoryRepo(db)
	prod := kafka.NewProducer(cfg.Kafka.Brokers)
	uc := usecase.NewInventoryUsecase(repo, prod, cfg.Kafka.Topic)

	dhttp.RegisterMetrics()

	app := fiber.New(fiber.Config{
		ReadTimeout:  cfg.App.ReadTimeout,
		WriteTimeout: cfg.App.WriteTimeout,
	})
	app.Use(recover.New())
	app.Use(dhttp.MetricsMiddleware())

	h := dhttp.NewHandler(uc)
	dhttp.RegisterRoutes(app, h)

	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))
	app.Get("/healthz", func(c *fiber.Ctx) error { return c.SendString("ok") })

	log.Fatal(app.Listen(":" + itoa(cfg.App.Port)))
}

func itoa(n int) string {
	// avoid importing strconv in main; keep main small
	if n == 0 {
		return "0"
	}
	var b [32]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
