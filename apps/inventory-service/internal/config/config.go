package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	App   AppConfig
	DB    DBConfig
	Kafka KafkaConfig
}

type AppConfig struct {
	Name         string
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type DBConfig struct {
	PostgresURL string
}

type KafkaConfig struct {
	Brokers []string
	Topic   string
}

func Load() (Config, error) {
	port, err := envInt("PORT", 8080)
	if err != nil {
		return Config{}, fmt.Errorf("PORT: %w", err)
	}

	readTO, err := envDuration("READ_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, fmt.Errorf("READ_TIMEOUT: %w", err)
	}

	writeTO, err := envDuration("WRITE_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, fmt.Errorf("WRITE_TIMEOUT: %w", err)
	}

	pgURL := mustEnv("POSTGRES_URL")

	brokersCSV := envDefault("KAFKA_BROKERS", "kafka:9092")
	brokers := splitCSV(brokersCSV)

	topic := envDefault("KAFKA_TOPIC", "inventory.events")

	return Config{
		App: AppConfig{
			Name:         envDefault("APP_NAME", "inventory-service"),
			Port:         port,
			ReadTimeout:  readTO,
			WriteTimeout: writeTO,
		},
		DB: DBConfig{
			PostgresURL: pgURL,
		},
		Kafka: KafkaConfig{
			Brokers: brokers,
			Topic:   topic,
		},
	}, nil
}

func mustEnv(k string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		panic("missing env: " + k)
	}
	return v
}

func envDefault(k, d string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return d
	}
	return v
}

func envInt(k string, d int) (int, error) {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return d, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func envDuration(k string, d time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return d, nil
	}
	du, err := time.ParseDuration(v)
	if err != nil {
		return 0, err
	}
	return du, nil
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
