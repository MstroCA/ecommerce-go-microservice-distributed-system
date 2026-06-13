package kafka

import (
	"context"
	"encoding/json"

	"github.com/rs/zerolog/log"
	kafkago "github.com/segmentio/kafka-go"
)

type Consumer struct {
	brokers []string
	groupID string
}

func NewConsumer(brokers []string, groupID string) *Consumer {
	return &Consumer{brokers: brokers, groupID: groupID}
}

type baseEvent struct {
	EventType string                 `json:"event_type"`
	Payload   map[string]interface{} `json:"payload"`
}

func (c *Consumer) ConsumeTopics(ctx context.Context, topics []string, handler func(topic string, payload map[string]interface{})) {
	for _, topic := range topics {
		go func(t string) {
			r := kafkago.NewReader(kafkago.ReaderConfig{
				Brokers: c.brokers,
				Topic:   t,
				GroupID: c.groupID,
				MinBytes: 1,
				MaxBytes: 10e6,
			})
			defer r.Close()

			log.Info().Str("topic", t).Msg("consuming topic")
			for {
				m, err := r.ReadMessage(ctx)
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					log.Error().Err(err).Str("topic", t).Msg("read error")
					continue
				}

				var evt baseEvent
				if err := json.Unmarshal(m.Value, &evt); err != nil {
					log.Error().Err(err).Str("topic", t).Msg("unmarshal error")
					continue
				}

				handler(t, evt.Payload)
			}
		}(topic)
	}
}
