package rabbitmq

import (
	"encoding/json"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Consumer listens on the queue and processes incoming events.
// This is your "worker" — equivalent to a C# IHostedService / BackgroundService consumer.

type Consumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	queue   string
}

func NewConsumer(url, queue string) (*Consumer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	_, err = ch.QueueDeclare(queue, true, false, false, false, nil)
	if err != nil {
		return nil, err
	}

	return &Consumer{conn: conn, channel: ch, queue: queue}, nil
}

// orderEvent mirrors the payload shape published by the order service
type orderEvent struct {
	OrderID string      `json:"orderId"`
	Total   float64     `json:"total"`
	Items   []orderItem `json:"items"`
}

type orderItem struct {
	MenuItemID string  `json:"MenuItemID"`
	Quantity   int     `json:"Quantity"`
	UnitPrice  float64 `json:"UnitPrice"`
	Subtotal   float64 `json:"Subtotal"`
}

// Start begins consuming messages. Runs as a blocking loop — call in a goroutine.
// A goroutine is Go's lightweight thread — like Task.Run(() => ...) in C#,
// but much cheaper (you can spin up thousands of them).
func (c *Consumer) Start() error {
	msgs, err := c.channel.Consume(
		c.queue,
		"",    // consumer tag — auto-generated
		false, // auto-ack = false, we manually ack after processing
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	log.Printf("[Consumer] Listening on queue: %s", c.queue)

	// Range over a channel — blocks until the channel is closed.
	// In C#, this is like await foreach (var msg in channel.Reader.ReadAllAsync())
	for msg := range msgs {
		handleMessage(msg)
	}

	return nil
}

func handleMessage(msg amqp.Delivery) {
	var event orderEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		log.Printf("[Consumer] failed to parse message: %v", err)
		msg.Nack(false, false) // discard — don't requeue malformed messages
		return
	}

	// Structured log output — simulates kitchen display / notification trigger
	log.Printf("[Consumer] ==========[ NEW ORDER ]==========")
	log.Printf("[Consumer] Order ID : %s", event.OrderID)
	log.Printf("[Consumer] Total    : RM %.2f", event.Total)
	log.Printf("[Consumer] Items    : %d line(s)", len(event.Items))
	for _, item := range event.Items {
		log.Printf("[Consumer]   - MenuItemID: %s | Qty: %d | Unit: RM %.2f | Sub: RM %.2f",
			item.MenuItemID, item.Quantity, item.UnitPrice, item.Subtotal)
	}
	log.Printf("[Consumer] ================================")

	msg.Ack(false) // acknowledge — remove from queue
}

func (c *Consumer) Close() {
	c.channel.Close()
	c.conn.Close()
}
