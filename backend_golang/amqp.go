package main

import (
	"github.com/streadway/amqp"
	"log"
)

func main() {
	url := "amqp://LTAI5t8yZtzcymHhhkN5t6BM:WUybvKxZ9ulQADPtSlZNZlbgVlY5C0@1031528158909895.iot-amqp.cn-shanghai.aliyuncs.com:5671/<VHost>"
	// zRd8iDdHYrC1dxKZyf5B000100
	// iot-***.amqp.iothub.aliyuncs.com
	// 5671|61614

	conn, err := amqp.Dial(url)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %s", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %s", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(
		"yourQueueName", // 队列名称
		false,           // 是否持久化
		false,           // 是否自动删除
		false,           // 是否为排他队列
		false,           // 是否阻塞
		nil,             // 额外属性
	)
	if err != nil {
		log.Fatalf("Failed to declare a queue: %s", err)
	}

	body := "Hello World!"
	err = ch.Publish(
		"",     // 交换机
		q.Name, // 路由键
		false,  // 必须标志
		false,  // 立即标志
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(body),
		})
	if err != nil {
		log.Fatalf("Failed to publish a message: %s", err)
	}

	log.Printf(" [x] Sent %s", body)
}
