package events

import (
	"context"
	"github.com/yexuzz/interactive/internal/repository"
	"github.com/yexuzz/interactive/pkg/logger"
	"time"

	"github.com/IBM/sarama"
	"github.com/yexuzz/interactive/pkg/saramax"
)

type InteractiveReadEventConsumer struct {
	client   sarama.Client
	intrRepo repository.InteractiveRepository
	logger   logger.Logger
}

func NewInteractiveReadEventConsumer(client sarama.Client, intrRepo repository.InteractiveRepository, logger logger.Logger) *InteractiveReadEventConsumer {
	return &InteractiveReadEventConsumer{
		client:   client,
		intrRepo: intrRepo,
		logger:   logger,
	}
}

func (k *InteractiveReadEventConsumer) Start() error {
	cg, err := sarama.NewConsumerGroupFromClient("interactive", k.client)
	if err != nil {
		return err
	}

	go func() {
		err = cg.Consume(context.Background(), []string{"post_read"},
			saramax.NewHandler[ReadEvent](k.logger, k.Consume),
		)
	}()
	return err
}

func (k *InteractiveReadEventConsumer) Consume(msg *sarama.ConsumerMessage, evt ReadEvent) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return k.intrRepo.IncrReadCount(ctx, "post", evt.PostID)
}
