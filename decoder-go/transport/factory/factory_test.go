package factory

import (
	"DSC_Middleware_Core/transport/config"
	"testing"
)

// TestHTTPClientFactory 验证 HTTP 客户端池可按配置构建（不依赖外部服务在线）
func TestHTTPClientFactory(t *testing.T) {
	clientConfigs, err := config.LoadConfig("../../clients.example.yaml")
	if err != nil {
		t.Fatalf("load clients.example.yaml failed: %v", err)
	}
	for _, httpCfg := range clientConfigs.HTTP {
		client, err := HTTPClientFactory(httpCfg)
		if err != nil {
			t.Fatalf("HTTPClientFactory failed: %v", err)
		}
		if client == nil {
			t.Fatalf("HTTPClientFactory returned nil client")
		}
	}
}

// TestMQTTClientFactoryValidation 验证 MQTT 配置校验（不在单测中强连外部 Broker）
func TestMQTTClientFactoryValidation(t *testing.T) {
	_, err := MQTTClientFactory(config.MQTTConfig{Host: "127.0.0.1", Port: 1883, QoS: 5})
	if err == nil {
		t.Fatalf("expected error for invalid QoS=5")
	}
}
