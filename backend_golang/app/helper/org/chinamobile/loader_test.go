package chinamobile

import (
	"testing"

	"github.com/spf13/viper"
)

func TestConfigLoader(t *testing.T) {
	v := viper.New()

	v.Set("org.chinamobile.iot.test.accessId", "test-access-id")
	v.Set("org.chinamobile.iot.test.secretKey", "test-secret-key")
	v.Set("org.chinamobile.iot.test.subscriptionName", "test-subscription")
	v.Set("org.chinamobile.iot.test.brokerUrl", "pulsar+ssl://test:6651/")
	v.Set("org.chinamobile.iot.test.region", "domestic")

	loader := NewConfigLoader(v)

	config, err := loader.LoadConfig("test")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if config.IotAccessId != "test-access-id" {
		t.Errorf("Expected accessId 'test-access-id', got '%s'", config.IotAccessId)
	}

	if config.IotSecretKey != "test-secret-key" {
		t.Errorf("Expected secretKey 'test-secret-key', got '%s'", config.IotSecretKey)
	}

	if config.SubscriptionName != "test-subscription" {
		t.Errorf("Expected subscriptionName 'test-subscription', got '%s'", config.SubscriptionName)
	}

	if config.BrokerServerUrl != "pulsar+ssl://test:6651/" {
		t.Errorf("Expected brokerUrl 'pulsar+ssl://test:6651/', got '%s'", config.BrokerServerUrl)
	}
}

func TestConfigLoaderWithDefaults(t *testing.T) {
	v := viper.New()

	v.Set("org.chinamobile.iot.minimal.accessId", "minimal-id")
	v.Set("org.chinamobile.iot.minimal.secretKey", "minimal-key")

	loader := NewConfigLoader(v)

	config, err := loader.LoadConfig("minimal")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if config.SubscriptionName != "minimal-id-sub" {
		t.Errorf("Expected default subscriptionName 'minimal-id-sub', got '%s'", config.SubscriptionName)
	}

	if config.BrokerServerUrl != BrokerSSLServerUrlInternational {
		t.Errorf("Expected default brokerUrl '%s', got '%s'", BrokerSSLServerUrlInternational, config.BrokerServerUrl)
	}
}

func TestConfigLoaderMissingAccessId(t *testing.T) {
	v := viper.New()
	v.Set("org.chinamobile.iot.incomplete.secretKey", "test-key")

	loader := NewConfigLoader(v)

	_, err := loader.LoadConfig("incomplete")
	if err == nil {
		t.Error("Expected error for missing accessId, got nil")
	}
}

func TestConfigLoaderMissingSecretKey(t *testing.T) {
	v := viper.New()
	v.Set("org.chinamobile.iot.incomplete.accessId", "test-id")

	loader := NewConfigLoader(v)

	_, err := loader.LoadConfig("incomplete")
	if err == nil {
		t.Error("Expected error for missing secretKey, got nil")
	}
}

func TestCreateIoT(t *testing.T) {
	v := viper.New()

	v.Set("org.chinamobile.iot.create.accessId", "create-id")
	v.Set("org.chinamobile.iot.create.secretKey", "create-key")

	loader := NewConfigLoader(v)

	iot, err := loader.CreateIoT("create")
	if err != nil {
		t.Fatalf("Failed to create IoT: %v", err)
	}

	if iot == nil {
		t.Fatal("Expected non-nil IoT instance")
	}

	if iot.config.IotAccessId != "create-id" {
		t.Errorf("Expected accessId 'create-id', got '%s'", iot.config.IotAccessId)
	}
}


