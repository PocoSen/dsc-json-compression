package factory

import (
	"DSC_Middleware_Core/transport/config"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"time"
)

// MQTTClientFactory 创建MQTT客户端
func MQTTClientFactory(cfg config.MQTTConfig) (mqtt.Client, error) {
	// 设置默认值
	if cfg.ClientID == "" {
		cfg.ClientID = generateClientID() // 实现自己的ID生成逻辑
	}
	if cfg.QoS < 0 || cfg.QoS > 2 {
		return nil, fmt.Errorf("invalid QoS value: %d", cfg.QoS)
	}

	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s:%d", cfg.Host, cfg.Port))
	opts.SetClientID(cfg.ClientID)

	if cfg.Username != "" {
		opts.SetUsername(cfg.Username)
	}
	if cfg.Password != "" {
		opts.SetPassword(cfg.Password)
	}

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("MQTT连接失败: %v", token.Error())
	}

	// 自动订阅主题
	if cfg.Topic != "" {
		if token := client.Subscribe(cfg.Topic, byte(cfg.QoS), nil); token.Wait() && token.Error() != nil {
			return nil, fmt.Errorf("订阅主题失败: %v", token.Error())
		}
	}

	return client, nil
}

// 示例ID生成（实际项目需要更完善的实现）
func generateClientID() string {
	return fmt.Sprintf("client_%d", time.Now().UnixNano())
}
