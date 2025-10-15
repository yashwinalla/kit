package queue

import (
	"context"
	"encoding/json"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

// Handler is helper for consuming queue messages.
type Handler[T any] struct {
	queue     Queue
	queueName string
	queueURL  string
	logger    *zap.Logger
	autoAck   bool
}

func NewHandler[T any](queue Queue, queueName string, queueURL string, logger *zap.Logger) *Handler[T] {
	return &Handler[T]{
		queue:     queue,
		queueName: queueName,
		queueURL:  queueURL,
		logger:    logger,
		autoAck:   true,
	}
}

func (h *Handler[T]) SetAutoAck(b bool) *Handler[T] {
	h.autoAck = b
	return h
}

// Consume queue messages and pass them to processing function.
func (h *Handler[T]) Consume(ctx context.Context) <-chan *T {

	vc := make(chan *T)

	go func() {
		msgs := h.queue.Consume(h.queueName, h.autoAck)

		for {
			select {
			case msg, ok := <-msgs:
				if !ok {
					// Retry on failure
					err := h.queue.Retry(ctx, h.queueURL, time.Second)
					if err != nil {
						h.logger.Error("Queue retry failed:", zap.String("queue", h.queueName), zap.Error(err))
						close(vc) // important to signal channel close
						return
					}
					msgs = h.queue.Consume(h.queueName, h.autoAck)
					continue
				}

				var v T
				if err := json.Unmarshal(msg.Body, &v); err != nil {
					h.logger.Error("Queue json unmarshal failed:", zap.String("queue", h.queueName), zap.Error(err))
					continue
				}

				vc <- &v

			case <-ctx.Done():
				h.logger.Info("Context done for queue", zap.String("queue", h.queueName))
				close(vc) // important to signal channel close
				return
			}
		}

	}()

	return vc
}

type ProcessResultType string

const (
	Ack    ProcessResultType = "ack"
	Nack   ProcessResultType = "nack"
	Reject ProcessResultType = "reject"
)

type ProcessResult struct {
	Type ProcessResultType
}

func NewAckProcessResult() ProcessResult {
	return ProcessResult{Type: Ack}
}

func NewNackProcessResult() ProcessResult {
	return ProcessResult{Type: Nack}
}

type Process[T any] func(v *T) ProcessResult

// ConsumeFunc reads queue messages and passes them to processing function.
func (h *Handler[T]) ConsumeFunc(ctx context.Context, process Process[T]) error {
	msgs := h.queue.Consume(h.queueName, h.autoAck)

	for {
		select {
		case msg, ok := <-msgs:
			if !ok {
				// Retry on failure
				err := h.queue.Retry(ctx, h.queueURL, time.Second)
				if err != nil {
					h.logger.Error("Queue retry failed:", zap.String("queue", h.queueName), zap.Error(err))
					return err
				}
				msgs = h.queue.Consume(h.queueName, h.autoAck)
				continue
			}

			var v T
			if err := json.Unmarshal(msg.Body, &v); err != nil {
				h.logger.Error("Queue json unmarshal failed:", zap.String("queue", h.queueName), zap.Error(err))
				continue
			}

			res := process(&v)
			h.handleProcessRes(res, msg)
		case <-ctx.Done():
			h.logger.Info("Context done for queue", zap.String("queue", h.queueName))
			return nil
		}
	}
}

func (h *Handler[T]) handleProcessRes(res ProcessResult, msg amqp.Delivery) {
	if h.autoAck {
		return
	}
	var err error
	switch res.Type {
	case Nack:
		err = msg.Nack(false, true)
	case Ack:
		err = msg.Ack(false)
	case Reject:
		err = msg.Reject(false)
	}
	if err != nil {
		h.logger.Error("Failed to process result", zap.String("type", string(res.Type)), zap.Error(err))
	}
}
