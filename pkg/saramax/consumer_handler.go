package saramax

import (
	"encoding/json"
	"github.com/yexuzz/interactive/pkg/logger"

	"github.com/IBM/sarama"
)

type HandlerV1[T any] func(msg *sarama.ConsumerMessage, t T) error

type Handler[T any] struct {
	logger logger.Logger
	fn     func(msg *sarama.ConsumerMessage, t T) error
}

func NewHandler[T any](logger logger.Logger, fn func(msg *sarama.ConsumerMessage, t T) error) *Handler[T] {
	return &Handler[T]{
		logger: logger,
		fn:     fn,
	}
}

func (h *Handler[T]) Setup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (h *Handler[T]) Cleanup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (h *Handler[T]) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	msgs := claim.Messages()
	for msg := range msgs {
		var t T
		err := json.Unmarshal(msg.Value, &t)
		if err != nil {
			h.logger.Error("反序列化消息失败",
				logger.String("topic", msg.Topic),
				logger.Int32("partition", msg.Partition),
				logger.Int64("offset", msg.Offset),
				logger.Error(err),
			)
			continue
		}
		err = h.fn(msg, t)
		//这里可以重试
		if err != nil {
			h.logger.Error("处理消息失败",
				logger.String("topic", msg.Topic),
				logger.Int32("partition", msg.Partition),
				logger.Int64("offset", msg.Offset),
				logger.Error(err),
			)
		} else {
			session.MarkMessage(msg, "")
		}
	}
	return nil
}
