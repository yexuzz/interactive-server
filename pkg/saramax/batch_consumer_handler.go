package saramax

import (
	"context"
	"encoding/json"
	"github.com/IBM/sarama"
	"github.com/yexuzz/interactive/pkg/logger"
	"time"
)

type Option[T any] func(*BatchHandler[T])

type BatchHandler[T any] struct {
	logger        logger.Logger
	fn            func(msgs []*sarama.ConsumerMessage, ts []T) error
	batchSize     int
	batchDuration time.Duration
}

func WithBatchSize[T any](size int) Option[T] {
	return func(b *BatchHandler[T]) {
		b.batchSize = size
	}
}

func WithBatchDuration[T any](d time.Duration) Option[T] {
	return func(b *BatchHandler[T]) {
		b.batchDuration = d
	}
}

func NewBatchHandler[T any](logger logger.Logger, fn func(msgs []*sarama.ConsumerMessage, ts []T) error, opts ...Option[T]) *BatchHandler[T] {
	b := &BatchHandler[T]{
		logger:        logger,
		fn:            fn,
		batchSize:     100,         // 默认值
		batchDuration: time.Second, // 默认值
	}

	for _, opt := range opts {
		opt(b)
	}

	return b
}

func (h *BatchHandler[T]) Setup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (h *BatchHandler[T]) Cleanup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (h *BatchHandler[T]) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	msgChs := claim.Messages()

	for {
		ctx, cancel := context.WithTimeout(context.Background(), h.batchDuration)
		//var last *sarama.ConsumerMessage
		done := false
		msgs := make([]*sarama.ConsumerMessage, 0, h.batchSize)
		ts := make([]T, 0, h.batchSize)

		for i := 0; i < h.batchSize && !done; i++ {
			select {
			case <-ctx.Done():
				done = true
			case msg, ok := <-msgChs:
				if !ok {
					cancel()
					return nil
				}
				//last = msg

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

				msgs = append(msgs, msg)
				ts = append(ts, t)
			}
		}
		cancel()
		err := h.fn(msgs, ts)
		if err != nil {
			h.logger.Error("调用业务批量接口失败", logger.Error(err))
		}

		for _, msg := range msgs {
			session.MarkMessage(msg, "")
		}
		//if last != nil {
		//	session.MarkMessage(last, "")
		//}
	}
}
