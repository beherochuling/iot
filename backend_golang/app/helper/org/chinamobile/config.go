package chinamobile

const (
	BrokerSSLServerUrlDomestic     = "pulsar+ssl://iot-north-mq.heclouds.com:6651/"
	BrokerSSLServerUrlInternational = "pulsar+ssl://203.142.111.134:11006/"
)

type Config struct {
	BrokerServerUrl  string
	IotAccessId      string
	IotSecretKey     string
	SubscriptionName string
	AllowInsecureTLS bool
}

func NewConfig(iotAccessId, iotSecretKey string) *Config {
	return &Config{
		BrokerServerUrl:  BrokerSSLServerUrlInternational,
		IotAccessId:      iotAccessId,
		IotSecretKey:     iotSecretKey,
		SubscriptionName: iotAccessId + "-sub",
		AllowInsecureTLS: true,
	}
}

func (c *Config) UseDomestic() *Config {
	c.BrokerServerUrl = BrokerSSLServerUrlDomestic
	return c
}

func (c *Config) UseInternational() *Config {
	c.BrokerServerUrl = BrokerSSLServerUrlInternational
	return c
}

func (c *Config) WithSubscriptionName(name string) *Config {
	c.SubscriptionName = name
	return c
}

func (c *Config) WithBrokerUrl(url string) *Config {
	c.BrokerServerUrl = url
	return c
}


