package publisher

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"skyhouse-go/internal/infrastructure/rabbitmq"
)

type EventPublisher struct {
	rmq *rabbitmq.RabbitMQ
}

func NewEventPublisher(rmq *rabbitmq.RabbitMQ) *EventPublisher {
	return &EventPublisher{rmq: rmq}
}

func (p *EventPublisher) Publish(ctx context.Context, exchange, routingKey string, message interface{}) error {
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	err = p.rmq.Channel().PublishWithContext(
		ctx,
		exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}

func (p *EventPublisher) DeclareExchange(name, kind string) error {
	return p.rmq.Channel().ExchangeDeclare(
		name,
		kind,
		true,
		false,
		false,
		false,
		nil,
	)
}

func (p *EventPublisher) DeclareQueue(name string) (amqp.Queue, error) {
	return p.rmq.Channel().QueueDeclare(
		name,
		true,
		false,
		false,
		false,
		nil,
	)
}
