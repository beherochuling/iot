package amqp

import (
	"context"
	"fmt"
	amqp "github.com/Azure/go-amqp"
	"time"
)

type Config struct {
	Address  string `json:"address"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewManager(cfg *Config) *Manager {
	return &Manager{
		address:  cfg.Address,
		username: cfg.Username,
		password: cfg.Password,
	}
}

type Manager struct {
	ctx      context.Context
	client   *amqp.Client
	session  *amqp.Session
	receiver *amqp.Receiver

	// 配置
	address  string
	username string
	password string
}

func (r *Manager) startReceiveMessage(ctx context.Context) {
	// ctx, _ = context.WithCancel(ctx)
	err := r.generateReceiverWithRetry(ctx)
	if nil != err {
		return
	}
	defer func() {
		err := r.receiver.Close(ctx)
		if err != nil {
			fmt.Printf("AMQP receiver close: %v\n", err)
		}
		err = r.session.Close(ctx)
		if err != nil {
			fmt.Printf("AMQP session close: %v\n", err)
		}
		err = r.client.Close()
		if err != nil {
			fmt.Printf("AMQP client close: %v\n", err)
		}
	}()

	for {
		message, err := r.receiver.Receive(ctx)

		if nil == err {
			go r.processMessage(message)
			err := message.Accept()
			if err != nil {
				fmt.Printf("AMQP message accept error: %v\n", err)
			}
		} else {
			fmt.Println("amqp receive data error:", err)

			select {
			case <-ctx.Done():
				return
			default:
			}

			err := r.generateReceiverWithRetry(ctx)
			if nil != err {
				return
			}
		}
	}
}
func (r *Manager) generateReceiverWithRetry(ctx context.Context) error {
	duration := 10 * time.Millisecond
	maxDuration := 20000 * time.Millisecond
	times := 1

	for {
		select {
		case <-ctx.Done():
			return amqp.ErrConnClosed
		default:
		}

		err := r.generateReceiver()
		if nil != err {
			time.Sleep(duration)
			if duration < maxDuration {
				duration *= 2
			}
			fmt.Println("amqp connect retry,times:", times, ",duration:", duration)
			times++
		} else {
			fmt.Println("amqp connect init success")
			return nil
		}
	}
}
func (r *Manager) generateReceiver() error {
	if r.session != nil {
		receiver, err := r.session.NewReceiver(
			amqp.LinkSourceAddress("/queue-name"),
			amqp.LinkCredit(20),
		)

		if err == nil {
			r.receiver = receiver
			return nil
		}
	}

	if r.client != nil {
		err := r.client.Close()
		if err != nil {
			fmt.Println(err)
		}
	}

	client, err := amqp.Dial(r.address, amqp.ConnSASLPlain(r.username, r.password))
	if err != nil {
		return err
	}
	r.client = client

	session, err := client.NewSession()
	if err != nil {
		return err
	}
	r.session = session

	receiver, err := r.session.NewReceiver(
		amqp.LinkSourceAddress("/queue-name"),
		amqp.LinkCredit(20),
	)
	if err != nil {
		return err
	}
	r.receiver = receiver

	return nil
}
func (r *Manager) processMessage(message *amqp.Message) {
	fmt.Println("data received:", string(message.GetData()), " properties:", message.ApplicationProperties)
}
