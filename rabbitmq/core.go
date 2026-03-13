package rabbitmq

// 这里定义一些交换机/队列/绑定的配置，供快速声明
// 若需要更复杂的配置可以进行结构体的修改
// 目前仅支持使用 TODO 后续可能会进行扩展

// ExchangeConfig 交换机配置
type ExchangeConfig struct {
	Name       string
	Type       string
	Durable    bool // 是否持久化
	AutoDelete bool // 是否自动删除
}

// QueueConfig 队列配置
type QueueConfig struct {
	Name       string
	Durable    bool
	AutoDelete bool
	Exclusive  bool // 是否排它
}

// BindingConfig 绑定配置
type BindingConfig struct {
	QueueName    string
	ExchangeName string
	RoutingKeys  []string // 路由键切片（支持多个）
}
