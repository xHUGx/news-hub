package broker

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

const FetchQueueName = "fetch_tasks"

// FetchTask — сообщение, которое летает через очередь RabbitMQ
type FetchTask struct {
	SourceID int64  `json:"source_id"`
	FeedURL  string `json:"feed_url"`
}

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMQ(url string) (*RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("connect to rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("open rabbitmq channel: %w", err)
	}

	// Объявляем очередь (durable: true — очередь переживёт перезапуск RabbitMQ)
	_, err = ch.QueueDeclare(
		FetchQueueName,
		true,  // durable
		false, // autoDelete
		false, // exclusive
		false, // noWait
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("declare queue: %w", err)
	}
	return &RabbitMQ{conn: conn, channel: ch}, nil
}

func (r *RabbitMQ) Close() {
	if r.channel != nil {
		_ = r.channel.Close()
	}
	if r.conn != nil {
		_ = r.conn.Close()
	}
}

// Publish отправляет задачу на парсинг в очередь
func (r *RabbitMQ) Publish(ctx context.Context, task FetchTask) error {
	body, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("marshal task: %w", err)
	}

	return r.channel.PublishWithContext(
		ctx,
		"",             // стандартный exchange
		FetchQueueName, // имя очереди
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent, // сохранять сообщение на диск
			ContentType:  "application/json",
			Body:         body,
		},
	)
}

// Consume запускает чтение задач из очереди и передаёт каждую в функцию-обработчик handler
func (r *RabbitMQ) Consume(ctx context.Context, handler func(ctx context.Context, task FetchTask) error) error {
	msgs, err := r.channel.Consume(
		FetchQueueName,
		"",    // consumer tag
		false, // autoAck = false (подтверждаем вручную только после сохранения в БД!)
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("start consuming: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case d, ok := <-msgs:
			if !ok {
				return fmt.Errorf("rabbitmq channel closed")
			}

			var task FetchTask
			if err := json.Unmarshal(d.Body, &task); err != nil {
				// Битый JSON удаляем из очереди без повтора (requeue = false)
				_ = d.Nack(false, false)
				continue
			}

			if err := handler(ctx, task); err != nil {
				// Если парсинг/БД временно упали, возвращаем задачу в очередь (requeue = true)
				_ = d.Nack(false, true)
				continue
			}

			// Всё прошло успешно — подтверждаем удаление задачи из очереди
			_ = d.Ack(false)
		}
	}
}
