package rabbitmq

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Publisher wraps a RabbitMQ channel and publishes messages to an exchange.
// Think of it like a typed IMessageBus in C# (MassTransit / NServiceBus style).

type Publisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	queue   string
}

func NewPublisher(url, queue string) (*Publisher, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	// Declare the queue — idempotent, safe to call on every startup
	_, err = ch.QueueDeclare(
		queue,
		true,  // durable — survives broker restart (like a persistent queue in MSMQ)
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,
	)
	if err != nil {
		return nil, err
	}

	return &Publisher{conn: conn, channel: ch, queue: queue}, nil
}

func (p *Publisher) Publish(eventType string, payload []byte) error {
	err := p.channel.Publish(
		"",      // default exchange
		p.queue, // routing key = queue name
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Type:        eventType,
			Body:        payload,
		},
	)
	if err != nil {
		log.Printf("[Publisher] failed to publish event %s: %v", eventType, err)
	}
	return err
}

func (p *Publisher) Close() {
	p.channel.Close()
	p.conn.Close()
}
