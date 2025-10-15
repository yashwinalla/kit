// queue package interfaces rabbitmq.
package queue

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/cenkalti/backoff/v4"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Queue interface all both Rabbit and mock queues.
type Queue interface {
	Declare(queue string) error
	Bind(queue, key, exchange string) error

	Publish(exchange, queue string, mandatory bool, msg []byte) error
	PublishJSON(exchange, queue string, mandatory bool, body interface{}) error
	PublishWithRoutingKey(exchange, routingKey string, mandatory bool, msg []byte) error
	PublishJSONWithRoutingKey(exchange, routingKey string, mandatory bool, body interface{}) error

	Consume(queue string, autoAck bool) <-chan amqp.Delivery

	Acknowledge(deliveryTag uint64, multiple bool) error
	Reject(deliveryTag uint64, multiple bool) error
	Requeue(deliveryTag uint64, multiple bool) error
	Retry(ctx context.Context, server string, maxElapsedTime time.Duration) error
}

var _ Queue = (*RabbitQueue)(nil)

// Queue provides methods to publish or receive messages from rabbitmq.
type RabbitQueue struct {
	connection *amqp.Connection
	channel    *amqp.Channel
}

// Connect to the queue.
func Connect(server string) *RabbitQueue {
	conn, err := amqp.Dial(server)
	if err != nil {
		log.Fatalf("Fatal error: unable to connect to RMQ: %v", err)
	}

	go func() {
		err := <-conn.NotifyClose(make(chan *amqp.Error))
		if err != nil {
			log.Fatalf("Fatal error: connection lost to RMQ: %v", err)
		}
	}()

	channel, err := conn.Channel()
	if err != nil {
		log.Fatalf("Fatal error: unable to connect to RMQ channel: %v", err)
	}

	return &RabbitQueue{
		connection: conn,
		channel:    channel,
	}
}

// Declare queue in amqp.
func (q *RabbitQueue) Declare(queue string) error {
	_, err := q.channel.QueueDeclare(
		queue, // name
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	return err
}

// Bind queue to specific exchange and routing key.
func (q *RabbitQueue) Bind(queue, key, exchange string) error {
	err := q.channel.QueueBind(
		queue,    // name
		key,      // routing key
		exchange, // exchange
		false,    // no-wait
		nil,      // arguments
	)
	return err
}

// Publish to amqp.
func (q *RabbitQueue) Publish(exchange, queue string, mandatory bool, msg []byte) error {
	return q.channel.Publish(
		exchange,
		queue,
		mandatory,
		false, // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			ContentType:  "text/plain",
			Body:         msg,
		})
}

// Publish a single message serialized as JSON.
func (q *RabbitQueue) PublishJSON(exchange, queue string, mandatory bool, body interface{}) error {
	js, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return q.Publish(exchange, queue, mandatory, js)
}

// PublishWithRoutingKey publishes to an exchange using a routing key.
func (q *RabbitQueue) PublishWithRoutingKey(exchange, routingKey string, mandatory bool, msg []byte) error {
	return q.channel.Publish(
		exchange,
		routingKey,
		mandatory,
		false, // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			ContentType:  "text/plain",
			Body:         msg,
		})
}

// PublishJSONWithRoutingKey publishes a JSON message to an exchange using a routing key.
func (q *RabbitQueue) PublishJSONWithRoutingKey(exchange, routingKey string, mandatory bool, body interface{}) error {
	js, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return q.PublishWithRoutingKey(exchange, routingKey, mandatory, js)
}

// Consume is the amqp delivery channel.
func (q *RabbitQueue) Consume(queue string, autoAck bool) <-chan amqp.Delivery {
	msgs, err := q.channel.Consume(
		queue,   // queue
		"",      // consumer
		autoAck, // auto-ack
		false,   //exclusive
		false,   // non-local
		false,   // no-wait
		nil,     // args
	)

	if err != nil {
		log.Fatalf("Fatal error: unable to register RMQ consumer: %v", err)
	}
	return msgs
}

// Acknowledge messages.
func (q *RabbitQueue) Acknowledge(deliveryTag uint64, multiple bool) error {
	return q.channel.Ack(deliveryTag, multiple)
}

// Reject messages.
func (q *RabbitQueue) Reject(deliveryTag uint64, multiple bool) error {
	return q.channel.Nack(deliveryTag, multiple, false)
}

// Requeue messages.
func (q *RabbitQueue) Requeue(deliveryTag uint64, multiple bool) error {
	return q.channel.Nack(deliveryTag, multiple, true)
}

// Retry if the connection or channel is closed, call this method to cleanup and re-connect
func (q *RabbitQueue) Retry(ctx context.Context, server string, maxElapsedTime time.Duration) error {
	operation := func() error {

		// make sure that any associated connection and channel is closed
		if !q.connection.IsClosed() {
			q.connection.Close()
		}

		if !q.channel.IsClosed() {
			q.channel.Close()
		}

		// dial up the server and connect
		conn, err := amqp.Dial(server)
		if err != nil {
			return err
		}
		q.connection = conn

		// create a channel
		channel, err := conn.Channel()
		if err != nil {
			return err
		}
		q.channel = channel

		return nil
	}

	// create an exponential backoff strategy that has a limit based on the max amount of time to retry and
	// is context sensitive
	b := backoff.NewExponentialBackOff()
	b.MaxElapsedTime = maxElapsedTime
	bc := backoff.WithContext(b, ctx)

	// retry until either max duration reached or the context has been canceled
	return backoff.Retry(operation, bc)
}
