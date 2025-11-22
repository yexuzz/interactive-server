package ioc

import (
	"github.com/IBM/sarama"
	"github.com/spf13/viper"
	"github.com/yexuzz/interactive/internal/events"
	"github.com/yexuzz/interactive/pkg/saramax"
)

func InitKafka() sarama.Client {
	type Config struct {
		Addrs []string `yaml:"addrs"`
	}
	saramaConfig := sarama.NewConfig()
	saramaConfig.Producer.Return.Successes = true
	var cfg Config
	err := viper.UnmarshalKey("kafka", &cfg)
	if err != nil {
		panic(err)
	}
	client, err := sarama.NewClient(cfg.Addrs, saramaConfig)
	if err != nil {
		panic(err)
	}
	return client
}

// NewSyncProducer 初始化同步生产者
func NewSyncProducer(client sarama.Client) sarama.SyncProducer {
	res, err := sarama.NewSyncProducerFromClient(client)
	if err != nil {
		panic(err)
	}
	return res
}

// NewConsumers 初始化消费者
func NewConsumers(c1 *events.InteractiveReadEventConsumer) []saramax.Consumer {
	return []saramax.Consumer{
		c1,
	}
}
