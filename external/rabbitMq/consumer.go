package rabbitmq

import (
	"fmt"
	"log"
	"queue-server/external/crypto"

	"github.com/rabbitmq/amqp091-go"
)

func (c *RabbitMqClient) ConsumeMessageFromQueue(q amqp091.Queue, ch *amqp091.Channel) {

	msgs, err := ch.Consume(
		q.Name, // queueName
		"",     // consumer | reason: Consumer tag (unique name for this consumer). If empty, RabbitMQ auto-generates one.
		false,  // auto-ack | reason: Messages are automatically acknowledged — they are removed from the queue immediately, even if your consumer crashes mid-processing.
		false,  // exclusive | reason: Queue can be consumed by multiple consumers.
		false,  // no-local | reason: You’ll receive all messages, including those you might publish from this same connection.
		false,  // no-wait | reason: Wait for the server to confirm consumer creation before continuing.
		nil,    // args | reason: No extra arguments.
	)

	failOnError(err, "Failed to register a consumer")

	fmt.Printf("q.Name------------------: %v\n", q.Name)
	forever := make(chan struct{})

	go func() {
		for d := range msgs {
			log.Printf("Received a message: %s", d.Body)

			decryptedText, err := crypto.NewCryptoService().AES128Decrypt("2092EA0D88D38D2B974FC6CFC960A571", string(d.Body))
			if err != nil {
				failOnError(err, "Failed to decrypt ")
			}

			fmt.Printf("decryptedText: %v\n", decryptedText)

			err = d.Ack(false)
			failOnError(err, "Failed to acknowledge message")
		}

		close(forever)
	}()

	log.Printf("[*] Waiting for messages. To exit press CTRL+C")

	<-forever

}
