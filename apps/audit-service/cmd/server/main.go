package main

import (
	"context"
	"log"
	"time"

	"audit-service/internal/config"
	dhttp "audit-service/internal/delivery/http"
	"audit-service/internal/domain"
	"audit-service/internal/messaging/kafka"
	"audit-service/internal/repository/postgres"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/jackc/pgx/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := pgx.Connect(context.Background(), cfg.DB.PostgresURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close(context.Background())

	repo := postgres.NewAuditRepository(db)
	consumer := kafka.NewConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.Topic,
		cfg.Kafka.GroupID,
	)

	ctx := context.Background()

	go func() {
		err := consumer.Run(ctx, func(
			ctx context.Context,
			key string,
			value []byte,
			ts time.Time,
		) error {

			log := domain.NewAuditLog(
				"inventory_event",
				key,
				value,
				ts,
			)

			return repo.Insert(ctx, log)
		})
		if err != nil {
			log.Fatal(err)
		}
	}()

	app := fiber.New()

	// Tambahkan logger middleware untuk melihat semua request
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${method} ${path} - ${latency}\n",
	}))

	dhttp.RegisterHealth(app)

	// Tambahkan metrics endpoint untuk Prometheus
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))
	app.Get("/healthz", func(c *fiber.Ctx) error { return c.SendString("ok") })

	log.Fatal(app.Listen(":" + itoa(cfg.App.Port)))
}

func itoa(n int) string {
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
