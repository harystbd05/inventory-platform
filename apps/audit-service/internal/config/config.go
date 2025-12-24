package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	App   AppConfig
	DB    DBConfig
	Kafka KafkaConfig
}

type AppConfig struct {
	Name string
	Port int
}

type DBConfig struct {
	PostgresURL string
}

type KafkaConfig struct {
	Brokers []string
	Topic   string
	GroupID string
}

func Load() (Config, error) {
	port, err := envInt("PORT", 8081)
	if err != nil {
		return Config{}, fmt.Errorf("PORT: %w", err)
	}

	return Config{
		App: AppConfig{
			Name: envDefault("APP_NAME", "audit-service"),
			Port: port,
		},
		DB: DBConfig{
			PostgresURL: mustEnv("POSTGRES_URL"),
		},
		Kafka: KafkaConfig{
			Brokers: splitCSV(envDefault("KAFKA_BROKERS", "kafka:9092")),
			Topic:   envDefault("KAFKA_TOPIC", "inventory.events"),
			GroupID: envDefault("KAFKA_GROUP", "audit-service"),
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
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return d
}

func envInt(k string, d int) (int, error) {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return d, nil
	}
	return strconv.Atoi(v)
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
