package main

import (
	"log"
	rabbitmq "queue-server/external/rabbitMq"
)

func main() {

	log.Println("Queue-server is up and running")

	mq := rabbitmq.InitializeRabbitMq("amqp://guest:guest@localhost:5672/")

	ch1 := mq.InitializeChannel()
	q := mq.QueueDeclare("web-hook", ch1)
	mq.PublishQueue(q, ch1)

	ch1ForPublish := mq.InitializeChannel()
	go mq.ConsumeMessageFromQueue(q, ch1ForPublish) // run concurrently

	ch2 := mq.InitializeChannel()
	qa := mq.QueueDeclare("web-hook-2", ch2)
	mq.PublishQueue(qa, ch2)

	ch2ForPublish := mq.InitializeChannel()
	go mq.ConsumeMessageFromQueue(qa, ch2ForPublish) // run concurrently

}
