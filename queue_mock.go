package queue

import (
	"context"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type MockQueue struct {
	Exchange   string
	Queue      string
	Key        string
	RoutingKey string
	Msg        []byte
	Body       interface{}
	Delivery   chan amqp.Delivery
}

var _ Queue = (*MockQueue)(nil)

func (m *MockQueue) Retry(ctx context.Context, server string, maxElapsedTime time.Duration) error {
	return nil
}

func (m *MockQueue) Declare(queue string) error {
	m.Queue = queue
	return nil
}

func (m *MockQueue) Bind(queue, key, exchange string) error {
	m.Queue = queue
	m.Key = key
	m.Exchange = exchange
	return nil
}

func (m *MockQueue) Publish(exchange string, queue string, mandatory bool, msg []byte) error {
	m.Exchange = exchange
	m.Queue = queue
	m.Msg = msg
	m.Body = nil
	return nil
}

func (m *MockQueue) PublishJSON(exchange string, queue string, mandatory bool, body interface{}) error {
	m.Exchange = exchange
	m.Queue = queue
	m.Msg = nil
	m.Body = body
	return nil
}

func (m *MockQueue) PublishWithRoutingKey(exchange, routingKey string, mandatory bool, msg []byte) error {
	m.Exchange = exchange
	m.RoutingKey = routingKey
	m.Msg = msg
	m.Body = nil
	return nil
}

func (m *MockQueue) PublishJSONWithRoutingKey(exchange, routingKey string, mandatory bool, body interface{}) error {
	m.Exchange = exchange
	m.RoutingKey = routingKey
	m.Msg = nil
	m.Body = body
	return nil
}

func (m *MockQueue) Consume(queue string, autoAck bool) <-chan amqp.Delivery {
	m.Queue = queue
	if m.Delivery == nil {
		// buffered channel so it would not block.
		m.Delivery = make(chan amqp.Delivery, 1)
	}
	return m.Delivery
}

func (m *MockQueue) Acknowledge(deliveryTag uint64, multiple bool) error {
	return nil
}

func (m *MockQueue) Reject(deliveryTag uint64, multiple bool) error {
	return nil
}

func (m *MockQueue) Requeue(deliveryTag uint64, multiple bool) error {
	return nil
}
