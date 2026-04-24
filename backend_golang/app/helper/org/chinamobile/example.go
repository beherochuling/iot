package chinamobile

import (
	"log"
	"time"
)

func ExampleBasicUsage() {
	config := NewConfig(
		"your-access-id",
		"your-secret-key",
	)

	config.UseInternational()

	iot := NewChinaMobileIoT(config)

	handler := func(message *PulsarMessage) error {
		log.Printf("Received message:")
		log.Printf("  MessageID: %s", message.MessageID)
		log.Printf("  PublishTime: %d", message.PublishTime)
		log.Printf("  Payload: %s", message.Payload)
		log.Printf("  DecryptedData: %s", message.DecryptedData)
		return nil
	}

	err := iot.StartConsumer(handler)
	if err != nil {
		log.Fatal(err)
	}

	time.Sleep(60 * time.Second)

	err = iot.StopConsumer()
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleCustomConfiguration() {
	config := NewConfig("access-id", "secret-key")

	config.UseDomestic().
		WithSubscriptionName("my-subscription").
		WithBrokerUrl("pulsar+ssl://custom-url:6651/")

	iot := NewChinaMobileIoT(config)

	handler := func(message *PulsarMessage) error {
		log.Printf("DecryptedData: %s", message.DecryptedData)
		return nil
	}

	_ = iot.StartConsumer(handler)
}


