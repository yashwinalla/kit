//go:build integration
// +build integration

package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/hivemindd/kit/zaplog"
)

type Notification struct {
	Text string `json:"text"`
}

func TestConsume(t *testing.T) {
	logger := zaplog.Setup("experiment")
	defer logger.Sync()

	rabbitURI := "amqp://localhost:5672"
	queueName := "event_user"
	ctx := context.Background()

	// Prepare and send message
	q := Connect(rabbitURI)

	sendMessage(t, q, queueName, "123")
	sendMessage(t, q, queueName, "456")
	sendMessage(t, q, queueName, "789")

	// Read message
	h := NewHandler[Notification](q, queueName, rabbitURI, logger)

	for v := range h.Consume(ctx) {
		fmt.Printf("Received: %v\n", v)
	}

	/*h.ConsumeFunc(ctx, func(v *Notification) {
		fmt.Printf("Received: %v\n", v)
	})*/

}

func sendMessage(t *testing.T, q Queue, queueName, text string) {
	// Serialize request
	req, err := json.Marshal(&Notification{Text: text})
	if err != nil {
		t.Fatal("JSON marshal failed:", err)
	}

	// Publish message to queue
	err = q.Publish("", queueName, false, req)
	if err != nil {
		t.Fatal("Publish failed:", err)
	}

}
