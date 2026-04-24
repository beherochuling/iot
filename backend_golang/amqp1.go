package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"log"
	"time"

	"github.com/streadway/amqp"
)

type AMQPConfig struct {
	AccessKey       string
	AccessSecret    string
	ConsumerGroupId string
	IotInstanceId   string
	ClientId        string
	Host            string
	ConnectionCount int
}

func main() {
	config := AMQPConfig{
		AccessKey:       "LTAI5t8yZtzcymHhhkN5t6BM",
		AccessSecret:    "WUybvKxZ9ulQADPtSlZNZlbgVlY5C0@1031528158909895",
		ConsumerGroupId: "zRd8iDdHYrC1dxKZyf5B000100",
		IotInstanceId:   "",
		ClientId:        "slgoejgf",
		Host:            "1031528158909895.iot-amqp.cn-shanghai.aliyuncs.com",
		ConnectionCount: 4,
	}

	for i := 0; i < config.ConnectionCount; i++ {
		go func(index int) {
			err := connectAMQP(index, config)
			if err != nil {
				log.Fatalf("Failed to connect AMQP: %v", err)
			}
		}(i)
	}

	// Let the program run for 60 seconds
	time.Sleep(60 * time.Second)
	log.Println("Shutting down")
}
func connectAMQP(index int, config AMQPConfig) error {
	timeStamp := time.Now().Unix() * 1000
	signMethod := "hmacsha1"

	username := fmt.Sprintf("%s-%d|authMode=aksign,signMethod=%s,timestamp=%d,authId=%s,iotInstanceId=%s,consumerGroupId=%s|",
		config.ClientId, index, signMethod, timeStamp, config.AccessKey, config.IotInstanceId, config.ConsumerGroupId)
	signContent := fmt.Sprintf("authId=%s&timestamp=%d", config.AccessKey, timeStamp)
	password, err := doSign(signContent, config.AccessSecret, signMethod)
	if err != nil {
		return fmt.Errorf("failed to generate password: %v", err)
	}

	amqpURL := fmt.Sprintf("amqps://%s:%s@%s:5671/", username, password, config.Host)
	conn, err := amqp.DialTLS(amqpURL, nil)
	if err != nil {
		return fmt.Errorf("%v", err)
	}
	defer func(conn *amqp.Connection) {
		err := conn.Close()
		if err != nil {
			panic(err)
		}
	}(conn)

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open a channel: %v", err)
	}
	defer func(ch *amqp.Channel) {
		err := ch.Close()
		if err != nil {
			panic(err)
		}
	}(ch)

	q, err := ch.QueueDeclare(
		"default", // name
		false,     // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare a queue: %v", err)
	}

	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		true,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		return fmt.Errorf("failed to register a consumer: %v", err)
	}

	go func() {
		for d := range msgs {
			log.Printf("Received a message: %s", d.Body)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	select {}
}
func doSign(toSignString, secret, signMethod string) (string, error) {
	h := hmac.New(sha1.New, []byte(secret))
	if _, err := h.Write([]byte(toSignString)); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(h.Sum(nil)), nil
}

// YourConsumerGroupId`、`YourIotInstanceId`、`YourClientId`、`YourHost`
// amqp.DialTLS
