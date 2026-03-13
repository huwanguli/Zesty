package rabbitmq

import (
	"encoding/json"
	"zesty/logger"

	"github.com/streadway/amqp"
)

// MessageHandler 消息处理函数类型
type MessageHandler[T any] func(msg T, delivery amqp.Delivery) error

// GenericConsumer 通用消费者
type GenericConsumer[T any] struct {
	conn     *amqp.Connection
	channel  *amqp.Channel
	queueCfg QueueConfig
}

// NewGenericConsumer 创建通用消费者
func NewGenericConsumer[T any](exchangeCfg *ExchangeConfig, queueCfg QueueConfig, bindingCfg *BindingConfig) (*GenericConsumer[T], error) {
	conn, err := GetConn()
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	// 1.声明交换机（如果有）
	if exchangeCfg != nil {
		err = ch.ExchangeDeclare(
			exchangeCfg.Name,
			exchangeCfg.Type,
			exchangeCfg.Durable,
			exchangeCfg.AutoDelete,
			false,
			false,
			nil,
		)
		if err != nil {
			return nil, err
		}
	}
	// 2.声明队列
	_, err = ch.QueueDeclare(
		queueCfg.Name,
		queueCfg.Durable,
		queueCfg.AutoDelete,
		queueCfg.Exclusive,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}
	// 3.绑定队列到交换机
	if bindingCfg != nil {
		for _, key := range bindingCfg.RoutingKeys {
			err = ch.QueueBind(
				bindingCfg.QueueName,
				key,
				bindingCfg.ExchangeName,
				false,
				nil,
			)
			if err != nil {
				return nil, err
			}
		}
	}
	return &GenericConsumer[T]{
		conn:     conn,
		channel:  ch,
		queueCfg: queueCfg,
	}, nil
}

// StartConsuming 开始消费
// handler: 你的业务处理函数
func (c *GenericConsumer[T]) StartConsuming(handler MessageHandler[T]) error {
	deliveries, err := c.channel.Consume(
		c.queueCfg.Name,
		"",    // consumer tag
		false, // 手动 ACK
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}
	// 启动 goroutine 处理消息
	go func() {
		for d := range deliveries {
			var msg T
			if err := json.Unmarshal(d.Body, &msg); err != nil {
				logger.L().Error("Error unmarshalling message", "error", err)
				_ = d.Nack(false, false) // 不重新入队
				continue
			}
			// 调用用户的业务处理函数
			if err := handler(msg, d); err != nil {
				logger.L().Error("Error handling message", "error", err)
				_ = d.Nack(false, false)
			} else {
				_ = d.Ack(false)
			}
		}
	}()

	logger.L().Info("Consumer started")
	return nil
}

func (c *GenericConsumer[T]) Close() {
	_ = c.channel.Close()
	_ = c.conn.Close()
}
