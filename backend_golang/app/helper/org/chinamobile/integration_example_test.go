package chinamobile

import (
	"log"
	"testing"
	"time"
)

func TestIntegrationExample(t *testing.T) {
	t.Skip("Integration test - requires valid credentials and network connection")

	iotAccessId := "your-access-id"
	iotSecretKey := "your-secret-key"

	config := NewConfig(iotAccessId, iotSecretKey)
	config.UseInternational()

	iot := NewChinaMobileIoT(config)

	handler := func(message *PulsarMessage) error {
		log.Printf("========================================")
		log.Printf("Received IoT Message:")
		log.Printf("  MessageID: %s", message.MessageID)
		log.Printf("  PublishTime: %d", message.PublishTime)
		log.Printf("  Payload: %s", message.Payload)
		log.Printf("  DecryptedData: %s", message.DecryptedData)
		log.Printf("========================================")
		return nil
	}

	err := iot.StartConsumer(handler)
	if err != nil {
		t.Fatalf("Failed to start consumer: %v", err)
	}

	log.Println("Consumer started, waiting for messages...")
	time.Sleep(60 * time.Second)

	err = iot.StopConsumer()
	if err != nil {
		t.Fatalf("Failed to stop consumer: %v", err)
	}

	log.Println("Consumer stopped")
}

func TestIntegrationWithConfigLoader(t *testing.T) {
	t.Skip("Integration test - requires valid credentials in config file")

	loader := NewConfigLoader(nil)

	config, err := loader.LoadConfig("default")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	iot := NewChinaMobileIoT(config)

	handler := func(message *PulsarMessage) error {
		log.Printf("Received: %s", message.DecryptedData)
		return nil
	}

	err = iot.StartConsumer(handler)
	if err != nil {
		t.Fatalf("Failed to start consumer: %v", err)
	}

	time.Sleep(30 * time.Second)

	_ = iot.StopConsumer()
}


