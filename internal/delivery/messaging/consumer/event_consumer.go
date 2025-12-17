package consumer

import (
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
	"skyhouse-go/internal/infrastructure/rabbitmq"
)

type EventConsumer struct {
	rmq *rabbitmq.RabbitMQ
}

type MessageHandler func([]byte) error

func NewEventConsumer(rmq *rabbitmq.RabbitMQ) *EventConsumer {
	return &EventConsumer{rmq: rmq}
}

func (c *EventConsumer) Consume(queueName string, handler MessageHandler, workerCount int) error {
	msgs, err := c.rmq.Channel().Consume(
		queueName,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	// Start worker pool
	for i := 0; i < workerCount; i++ {
		go c.worker(msgs, handler)
	}

	return nil
}

func (c *EventConsumer) worker(msgs <-chan amqp.Delivery, handler MessageHandler) {
	for msg := range msgs {
		if err := handler(msg.Body); err != nil {
			log.Printf("Failed to handle message: %v", err)
			msg.Nack(false, true)
			continue
		}
		msg.Ack(false)
	}
}

func (c *EventConsumer) DeclareQueue(name string) (amqp.Queue, error) {
	return c.rmq.Channel().QueueDeclare(
		name,
		true,
		false,
		false,
		false,
		nil,
	)
}

func (c *EventConsumer) BindQueue(queueName, exchange, routingKey string) error {
	return c.rmq.Channel().QueueBind(
		queueName,
		routingKey,
		exchange,
		false,
		nil,
	)
}
