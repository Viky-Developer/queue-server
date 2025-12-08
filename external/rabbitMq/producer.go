package rabbitmq

import (
	"context"
	"fmt"
	"log"
	"queue-server/external/crypto"
	"time"

	"github.com/rabbitmq/amqp091-go"

)

func (c *RabbitMqClient) QueueDeclare(queueName string, ch *amqp091.Channel) amqp091.Queue {

	fmt.Printf("queueName: %v\n", queueName)
	q, err := ch.QueueDeclare(
		queueName, // queueName | reason: RabbitMQ generates a unique queue name for you
		false,      // durable | reason: For a simple demo or temporary queue, you may not care about persistence.
		false,      // autoDelete | reason: You want the queue to stay even if there are temporarily no consumers.
		false,      // exclusive | reason: You want the queue to be usable by multiple connections (typical in producer-consumer setups).
		false,      // no-wait | reason: You want confirmation that the queue exists. This avoids subtle bugs if the queue wasn’t actually created.
		nil,        // arguments | reason: No extra behavior is needed; just a basic queue.
	)

	failOnError(err, "Failed to declare queue")

	return q
}

func (c *RabbitMqClient) PublishQueue(q amqp091.Queue, ch *amqp091.Channel) {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	body := "Testing web-hook body"
	encryptedText, err := crypto.NewCryptoService().AES128Encrypt("2092EA0D88D38D2B974FC6CFC960A571", body)
	if err != nil {
		failOnError(err, "Failed encrypt")
	}

	err = ch.PublishWithContext(ctx,
		"",     // exchange | reason: You are sending the message directly to a queue (q.Name) without creating a custom exchange.
		q.Name, // routing key | reason: Since you are using the default exchange, the routing key must match the queue name.
		false,  // mandatory | reason: You know the queue exists (q.Name), so you don’t need this safety check.
		false,  // immediate | reason: Most apps don’t need this “instant delivery” requirement; they want the message stored until a consumer arrives.
		amqp091.Publishing{
			ContentType: "text/plain",
			Body:        []byte(encryptedText),
		})

	failOnError(err, "Failed to publish a message")

	log.Println("Publishing queue")

	fmt.Printf("body: %v\n", body)
}
