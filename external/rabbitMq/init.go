package rabbitmq

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMqClient struct {
	conn *amqp.Connection
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}

func InitializeRabbitMq(url string) *RabbitMqClient {

	conn, err := amqp.Dial(url)
	failOnError(err, "Failed to connect to RabbitMQ")

	log.Println("Initialization successfully")

	return &RabbitMqClient{conn: conn}
}

func (c *RabbitMqClient) InitializeChannel() *amqp.Channel {

	ch, err := c.conn.Channel()
	failOnError(err, "Failed to open a channel")

	log.Println("Channel initialization successfully")
	return ch
}
