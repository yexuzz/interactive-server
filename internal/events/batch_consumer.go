package events

import (
	"context"
	"github.com/yexuzz/interactive/internal/repository"
	"github.com/yexuzz/interactive/pkg/logger"
	"time"

	"github.com/IBM/sarama"
	"github.com/yexuzz/interactive/pkg/saramax"
)

// PostReadEventBatchConsumer 批量阅读事件消费者
type PostReadEventBatchConsumer struct {
	client   sarama.Client
	intrRepo repository.InteractiveRepository
	logger   logger.Logger
}

func NewPostReadEventBatchConsumer(client sarama.Client, intrRepo repository.InteractiveRepository, logger logger.Logger) *PostReadEventBatchConsumer {
	return &PostReadEventBatchConsumer{
		client:   client,
		intrRepo: intrRepo,
		logger:   logger,
	}
}

func (k *PostReadEventBatchConsumer) Start() error {
	cg, err := sarama.NewConsumerGroupFromClient("interactive", k.client)
	if err != nil {
		return err
	}

	go func() {
		err = cg.Consume(context.Background(), []string{"post_read"},
			saramax.NewBatchHandler[ReadEvent](k.logger, k.Consume),
		)
	}()
	return err
}

func (k *PostReadEventBatchConsumer) Consume(msgs []*sarama.ConsumerMessage, evts []ReadEvent) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ids := make([]int64, 0, len(evts))
	err := k.intrRepo.BatchIncrReadCount(ctx, "post", ids)
	if err != nil {
		k.logger.Error("批量阅读计数增加失败", logger.Error(err))
	}
	return nil
}
