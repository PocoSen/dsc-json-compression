package config

import "testing"

func TestName(t *testing.T) {
	cfg, err := LoadConfig("../../clients.example.yaml")
	if err != nil {
		t.Fatalf("load clients.example.yaml failed: %v", err)
	}
	if len(cfg.HTTP) == 0 && len(cfg.MQTT) == 0 {
		t.Fatalf("expected at least one client entry")
	}
	for _, httpCfg := range cfg.HTTP {
		t.Logf("HTTP client target: %s:%d", httpCfg.URL, httpCfg.Port)
	}
	for _, mqttCfg := range cfg.MQTT {
		t.Logf("MQTT client target: %s:%d", mqttCfg.Host, mqttCfg.Port)
	}
}
