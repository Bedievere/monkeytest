package rabbitmq

import (
	"encoding/json"
	"fmt"

	amqp "github.com/streadway/amqp"
	"github.com/rs/zerolog/log"
)

type Config struct {
	URL string
}

type Client struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	cfg     *Config
}

func NewClient(cfg Config) (*Client, error) {
	conn, err := amqp.Dial(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	client := &Client{
		conn:    conn,
		channel: ch,
		cfg:     &cfg,
	}

	if err := client.setupExchanges(); err != nil {
		client.Close()
		return nil, err
	}

	return client, nil
}

func (c *Client) setupExchanges() error {
	if err := c.channel.ExchangeDeclare(
		"node.events",
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("failed to declare node.events exchange: %w", err)
	}

	if err := c.channel.ExchangeDeclare(
		"task.events",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("failed to declare task.events exchange: %w", err)
	}

	return nil
}

func (c *Client) Subscribe(queueName, routingKey string) (<-chan amqp.Delivery, error) {
	q, err := c.channel.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	if err := c.channel.QueueBind(
		q.Name,
		routingKey,
		"task.events",
		false,
		nil,
	); err != nil {
		return nil, fmt.Errorf("failed to bind queue: %w", err)
	}

	msgs, err := c.channel.Consume(
		q.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to register consumer: %w", err)
	}

	return msgs, nil
}

func (c *Client) PublishNodeEvent(event interface{}) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	return c.channel.Publish(
		"node.events",
		"",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

func (c *Client) PublishTask(nodeID string, task interface{}) error {
	body, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	return c.channel.Publish(
		"task.events",
		fmt.Sprintf("worker.%s.tasks", nodeID),
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

func (c *Client) PublishTaskStatus(status interface{}) error {
	body, err := json.Marshal(status)
	if err != nil {
		return fmt.Errorf("failed to marshal status: %w", err)
	}

	return c.channel.Publish(
		"task.events",
		"task.status",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

func (c *Client) Close() error {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (msg amqp.Delivery) Unmarshal(v interface{}) error {
	return json.Unmarshal(msg.Body, v)
}
