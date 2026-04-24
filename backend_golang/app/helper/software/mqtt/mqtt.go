package mqtt

import (
	"context"
	"fmt"

	"github.com/eclipse/paho.mqtt.golang"
)

type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	ClientId string
}

type Callback func(string, []byte)

func NewManager(ctx context.Context, cfg *Config) *Manager {
	opts := mqtt.NewClientOptions().AddBroker(fmt.Sprintf("tcp://%s:%d", cfg.Host, cfg.Port))
	opts.SetClientID(cfg.ClientId)
	opts.SetUsername(cfg.Username)
	opts.SetPassword(cfg.Password)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		println("Connection error:", token.Error().Error())

		return nil
	}

	return &Manager{
		ctx:    ctx,
		client: client,
	}
}

type Manager struct {
	ctx    context.Context
	client mqtt.Client
}

func (r Manager) Subscribe(topic string, qos byte, callback Callback) {
	if token := r.client.Subscribe(topic, qos, func(client mqtt.Client, msg mqtt.Message) {
		callback(msg.Topic(), msg.Payload())
	}); token.Wait() && token.Error() != nil {
		println("Subscribe error:", token.Error().Error())
	}
}
func (r Manager) Publish(topic string, qos byte, data []byte) {
	if token := r.client.Publish(topic, qos, false, data); token.Wait() && token.Error() != nil {
		println("Publish error: ", token.Error().Error())
	}
}
