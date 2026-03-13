package rabbitmq

import (
	"fmt"
	"zesty/logger"
	"zesty/settings"

	"github.com/streadway/amqp"
)

var rc *amqp.Connection

// Init 初始化 RabbitMQ
func Init(mqc *settings.RabbitMQConfig) (err error) {
	dsn := fmt.Sprintf("amqp://%s:%s@%s:%d/",
		mqc.User,
		mqc.Password,
		mqc.Host,
		mqc.Port,
	)
	rc, err = amqp.Dial(dsn)
	if err != nil {
		logger.L().Error("Failed to connect to RabbitMQ", "error", err)
		return err
	}
	return nil
}

func Close() {
	if rc != nil {
		_ = rc.Close()
		return
	}
}

func GetConn() (*amqp.Connection, error) {
	if rc == nil {
		return nil, fmt.Errorf("RabbitMQ connection is not initialized")
	}
	return rc, nil
}
