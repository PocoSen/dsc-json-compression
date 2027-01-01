package config

// HTTPConfig HTTP客户端配置结构
type HTTPConfig struct {
	URL         string      `yaml:"url"`
	Port        int         `yaml:"port"`
	Timeout     int         `yaml:"timeout"` // 秒
	RetryPolicy RetryPolicy `yaml:"retry_policy"`
}

// RetryPolicy 重试策略子结构
type RetryPolicy struct {
	Retries int `yaml:"retries"`
	Delay   int `yaml:"delay"` // 秒
}

// MQTTConfig MQTT客户端配置结构
type MQTTConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	ClientID string `yaml:"client_id"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Topic    string `yaml:"topic"`
	QoS      int    `yaml:"QoS"`
}

// ClientConfigs 顶层配置结构
type ClientConfigs struct {
	HTTP []HTTPConfig `yaml:"HTTP"`
	MQTT []MQTTConfig `yaml:"MQTT"`
}
