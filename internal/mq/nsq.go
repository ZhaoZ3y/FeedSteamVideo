// Package mq NSQ 消息队列管理package mq

package mq

import (
	"fmt"

	"github.com/ZhaoZ3y/feedvideo/internal/config"
	"github.com/nsqio/go-nsq"
)

// InitProducer 初始化 NSQ 生产者
func InitProducer(cfg *config.NSQConfig) (*nsq.Producer, error) {
	if len(cfg.NSQDAddrs) == 0 {
		return nil, fmt.Errorf("nsqd addresses is empty")
	}

	config := nsq.NewConfig()
	producer, err := nsq.NewProducer(cfg.NSQDAddrs[0], config)
	if err != nil {
		return nil, fmt.Errorf("failed to create nsq producer: %w", err)
	}

	return producer, nil
}

// InitConsumer 初始化 NSQ 消费者
func InitConsumer(topic, channel string, cfg *config.NSQConfig) (*nsq.Consumer, error) {
	if len(cfg.LookupdAddrs) == 0 {
		return nil, fmt.Errorf("lookupd addresses is empty")
	}

	config := nsq.NewConfig()
	consumer, err := nsq.NewConsumer(topic, channel, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create nsq consumer: %w", err)
	}

	if err := consumer.ConnectToNSQLookupds(cfg.LookupdAddrs); err != nil {
		return nil, fmt.Errorf("failed to connect to lookupd: %w", err)
	}

	return consumer, nil
}

// Close 关闭生产者
func CloseProducer(producer *nsq.Producer) error {
	producer.Stop()
	return nil
}

// CloseConsumer 关闭消费者
func CloseConsumer(consumer *nsq.Consumer) error {
	consumer.Stop()
	<-consumer.StopChan
	return nil
}

// MessageHandler 消息处理器接口
type MessageHandler interface {
	HandleMessage(message *nsq.Message) error
}
