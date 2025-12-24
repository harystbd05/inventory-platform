package kafka

import (
	"context"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

type Handler func(ctx context.Context, key string, value []byte, ts time.Time) error

type Consumer struct {
	reader *kafkago.Reader
}

func NewConsumer(
	brokers []string,
	topic string,
	groupID string,
) *Consumer {

	return &Consumer{
		reader: kafkago.NewReader(kafkago.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupID,
		}),
	}
}

func (c *Consumer) Run(
	ctx context.Context,
	handler Handler,
) error {

	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			return err
		}

		if err := handler(ctx, string(msg.Key), msg.Value, msg.Time); err == nil {
			_ = c.reader.CommitMessages(ctx, msg)
		}
	}
}
