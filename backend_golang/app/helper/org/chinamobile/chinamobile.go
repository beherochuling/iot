package chinamobile

import (
	"context"
	"fmt"
	"log"
)

type ChinaMobileIoT struct {
	config   *Config
	consumer *IoTConsumer
	ctx      context.Context
}

func NewChinaMobileIoT(config *Config) *ChinaMobileIoT {
	return &ChinaMobileIoT{
		config: config,
		ctx:    context.Background(),
	}
}

func (c *ChinaMobileIoT) StartConsumer(handler MessageHandler) error {
	consumer, err := NewIoTConsumer(c.config, handler)
	if err != nil {
		return fmt.Errorf("failed to create consumer: %w", err)
	}

	if err := consumer.Start(); err != nil {
		return fmt.Errorf("failed to start consumer: %w", err)
	}

	c.consumer = consumer
	log.Printf("ChinaMobile IoT consumer started successfully")
	return nil
}

func (c *ChinaMobileIoT) StopConsumer() error {
	if c.consumer != nil {
		return c.consumer.Stop()
	}
	return nil
}

func (c *ChinaMobileIoT) IsConsumerRunning() bool {
	if c.consumer != nil {
		return c.consumer.IsRunning()
	}
	return false
}


