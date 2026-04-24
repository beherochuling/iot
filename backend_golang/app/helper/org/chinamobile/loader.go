package chinamobile

import (
	"fmt"
	"github.com/spf13/viper"
)

type ConfigLoader struct {
	v *viper.Viper
}

func NewConfigLoader(v *viper.Viper) *ConfigLoader {
	return &ConfigLoader{v: v}
}

func (l *ConfigLoader) LoadConfig(profile string) (*Config, error) {
	basePath := fmt.Sprintf("org.chinamobile.iot.%s", profile)

	accessId := l.v.GetString(basePath + ".accessId")
	if accessId == "" {
		return nil, fmt.Errorf("accessId not found in config for profile: %s", profile)
	}

	secretKey := l.v.GetString(basePath + ".secretKey")
	if secretKey == "" {
		return nil, fmt.Errorf("secretKey not found in config for profile: %s", profile)
	}

	config := NewConfig(accessId, secretKey)

	region := l.v.GetString(basePath + ".region")
	if region == "domestic" {
		config.UseDomestic()
	} else {
		config.UseInternational()
	}

	if brokerUrl := l.v.GetString(basePath + ".brokerUrl"); brokerUrl != "" {
		config.WithBrokerUrl(brokerUrl)
	}

	if subscriptionName := l.v.GetString(basePath + ".subscriptionName"); subscriptionName != "" {
		config.WithSubscriptionName(subscriptionName)
	}

	return config, nil
}

func (l *ConfigLoader) CreateIoT(profile string) (*ChinaMobileIoT, error) {
	config, err := l.LoadConfig(profile)
	if err != nil {
		return nil, err
	}

	return NewChinaMobileIoT(config), nil
}

