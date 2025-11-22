package events

import (
	"context"
	"encoding/json"
	"github.com/IBM/sarama"
)

type Producer interface {
	ProducerReadEvent(ctx context.Context, evt ReadEvent) error
}

type KafkaSyncProducer struct {
	producer sarama.SyncProducer
	topic    string
}

func NewKafkaSyncProducer(producer sarama.SyncProducer) *KafkaSyncProducer {
	return &KafkaSyncProducer{
		producer: producer,
		topic:    "read_post",
	}
}

// ProducerReadEvent 生产阅读帖子消息
func (k *KafkaSyncProducer) ProducerReadEvent(ctx context.Context, evt ReadEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	_, _, err = k.producer.SendMessage(&sarama.ProducerMessage{
		Topic: k.topic,
		Value: sarama.ByteEncoder(data),
	})
	return err
}

type ReadEvent struct {
	UserID string
	PostID int64
}
