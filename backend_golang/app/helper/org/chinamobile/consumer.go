package chinamobile

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/apache/pulsar-client-go/pulsar"
)

type IoTConsumer struct {
	config         *Config
	client         pulsar.Client
	consumer       pulsar.Consumer
	messageHandler MessageHandler
	ctx            context.Context
	cancel         context.CancelFunc
}

func NewIoTConsumer(config *Config, handler MessageHandler) (*IoTConsumer, error) {
	if config.BrokerServerUrl == "" {
		return nil, fmt.Errorf("brokerServerUrl must be initialized")
	}
	if config.IotAccessId == "" {
		return nil, fmt.Errorf("iotAccessId must be initialized")
	}
	if config.IotSecretKey == "" {
		return nil, fmt.Errorf("iotSecretKey must be initialized")
	}
	if handler == nil {
		return nil, fmt.Errorf("messageHandler must be initialized")
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &IoTConsumer{
		config:         config,
		messageHandler: handler,
		ctx:            ctx,
		cancel:         cancel,
	}, nil
}

func (c *IoTConsumer) Start() error {
	auth := NewIoTAuthentication(c.config.IotAccessId, c.config.IotSecretKey)

	pulsarAuth, err := pulsar.NewAuthentication(auth.GetMethodName(), auth.GetToken())
	if err != nil {
		return fmt.Errorf("failed to create authentication: %w", err)
	}

	clientOptions := pulsar.ClientOptions{
		URL:                        c.config.BrokerServerUrl,
		OperationTimeout:           30 * time.Second,
		ConnectionTimeout:          30 * time.Second,
		TLSAllowInsecureConnection: c.config.AllowInsecureTLS,
		Authentication:             pulsarAuth,
	}

	client, err := pulsar.NewClient(clientOptions)
	if err != nil {
		return fmt.Errorf("failed to create pulsar client: %w", err)
	}
	c.client = client

	topic := fmt.Sprintf("%s/iot/event", c.config.IotAccessId)

	consumerOptions := pulsar.ConsumerOptions{
		Topic:            topic,
		SubscriptionName: c.config.SubscriptionName,
		Type:             pulsar.Failover,
	}

	consumer, err := client.Subscribe(consumerOptions)
	if err != nil {
		client.Close()
		return fmt.Errorf("failed to subscribe: %w", err)
	}
	c.consumer = consumer

	go c.receiveLoop()

	return nil
}

func (c *IoTConsumer) receiveLoop() {
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			msg, err := c.consumer.Receive(c.ctx)
			if err != nil {
				if c.ctx.Err() != nil {
					return
				}
				log.Printf("failed to receive message: %v", err)
				continue
			}

			if err := c.handleMessage(msg); err != nil {
				log.Printf("failed to handle message: %v", err)
			}

			c.consumer.Ack(msg)
		}
	}
}

func (c *IoTConsumer) handleMessage(msg pulsar.Message) error {
	payload := string(msg.Payload())

	var iotMessage IoTMessage
	if err := json.Unmarshal(msg.Payload(), &iotMessage); err != nil {
		return fmt.Errorf("failed to unmarshal message: %w", err)
	}

	decryptKey := c.config.IotSecretKey[8:24]
	decryptedData, err := DecryptAES(iotMessage.Data, decryptKey)
	if err != nil {
		return fmt.Errorf("failed to decrypt message: %w", err)
	}

	pulsarMsg := &PulsarMessage{
		MessageID:     msg.ID().String(),
		PublishTime:   msg.PublishTime().UnixMilli(),
		Payload:       payload,
		RawData:       msg.Payload(),
		DecryptedData: decryptedData,
	}

	return c.messageHandler(pulsarMsg)
}

func (c *IoTConsumer) Stop() error {
	if c.cancel != nil {
		c.cancel()
	}

	if c.consumer != nil {
		c.consumer.Close()
	}

	if c.client != nil {
		c.client.Close()
	}

	return nil
}

func (c *IoTConsumer) IsRunning() bool {
	return c.ctx.Err() == nil
}

