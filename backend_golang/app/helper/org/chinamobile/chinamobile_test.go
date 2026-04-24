package chinamobile

import (
	"log"
	"testing"
	"time"
)

func TestChinaMobileIoT(t *testing.T) {
	t.Skip("This is an integration test that requires real IoT credentials and server connection")

	iotAccessId := "4oTEZGOQiaodAjNrZV63"
	iotSecretKey := "ac9530883246409f821671779fda2899"

	config := NewConfig(iotAccessId, iotSecretKey)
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
		t.Fatalf("Failed to start consumer: %v", err)
	}

	if !iot.IsConsumerRunning() {
		t.Fatal("Consumer should be running")
	}

	time.Sleep(30 * time.Second)

	err = iot.StopConsumer()
	if err != nil {
		t.Fatalf("Failed to stop consumer: %v", err)
	}

	if iot.IsConsumerRunning() {
		t.Fatal("Consumer should not be running")
	}
}

func TestChinaMobileIoTConfig(t *testing.T) {
	iotAccessId := "test-access-id"
	iotSecretKey := "test-secret-key"

	config := NewConfig(iotAccessId, iotSecretKey)

	if config.IotAccessId != iotAccessId {
		t.Errorf("Expected IotAccessId %s, got %s", iotAccessId, config.IotAccessId)
	}

	if config.IotSecretKey != iotSecretKey {
		t.Errorf("Expected IotSecretKey %s, got %s", iotSecretKey, config.IotSecretKey)
	}

	if config.SubscriptionName != iotAccessId+"-sub" {
		t.Errorf("Expected SubscriptionName %s, got %s", iotAccessId+"-sub", config.SubscriptionName)
	}

	config.UseDomestic()
	if config.BrokerServerUrl != BrokerSSLServerUrlDomestic {
		t.Errorf("Expected BrokerServerUrl %s, got %s", BrokerSSLServerUrlDomestic, config.BrokerServerUrl)
	}

	config.UseInternational()
	if config.BrokerServerUrl != BrokerSSLServerUrlInternational {
		t.Errorf("Expected BrokerServerUrl %s, got %s", BrokerSSLServerUrlInternational, config.BrokerServerUrl)
	}

	customName := "custom-subscription"
	config.WithSubscriptionName(customName)
	if config.SubscriptionName != customName {
		t.Errorf("Expected SubscriptionName %s, got %s", customName, config.SubscriptionName)
	}
}

