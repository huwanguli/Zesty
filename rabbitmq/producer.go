package rabbitmq

import (
	"encoding/json"

	"github.com/streadway/amqp"
)

// 这里定义一个通用的生产者结构体，包含连接、频道和交换机等信息，可以根据需要进行扩展

type GenericProducer[T any] struct {
	conn     *amqp.Connection
	channel  *amqp.Channel
	exchange string
}

// NewGenericProducer 创建通用生产者
// T 消息体类型
func NewGenericProducer[T any](exchangeCfg *ExchangeConfig) (*GenericProducer[T], error) {
	conn, err := GetConn()
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	// 如果配置了交换机，就声明它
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
	return &GenericProducer[T]{
		conn:    conn,
		channel: ch,
		exchange: func() string {
			if exchangeCfg != nil {
				return exchangeCfg.Name
			}
			return ""
		}(),
	}, nil
}

// Publish 发送一条消息
// routingKey: 路由键
// msg: 消息体(泛型类型)
func (p *GenericProducer[T]) Publish(routingKey string, msg T) error {
	// 把数据转为 JSON 格式
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return p.channel.Publish(
		p.exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

func (p *GenericProducer[T]) Close() {
	_ = p.channel.Close()
	_ = p.conn.Close()
}
