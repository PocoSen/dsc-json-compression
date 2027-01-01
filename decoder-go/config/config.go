package config

import (
	"DSC_Middleware_Core/config/model"
	"gopkg.in/yaml.v3"
	"log"
	"os"
	"path/filepath"
	"sync"
)

type Config struct {
	System model.SystemCfg `yaml:"system"`
	Mysql  model.MysqlCfg  `yaml:"mysql"`
	Mqtt   model.MqttCfg   `yaml:"mqtt"`
	Dmc    model.DmcCfg    `yaml:"dmc"`
}

var (
	config     Config
	configOnce sync.Once
)

// loadConfig 只在第一次调用时读取并解析配置文件
func loadConfig() {
	configOnce.Do(func() {
		// 输出当前工作目录
		cwd, _ := os.Getwd()
		log.Printf("Current working directory: %s", cwd)

		// 优先使用 DSC_CONFIG 环境变量，默认读取工作目录下 config.yaml
		path := os.Getenv("DSC_CONFIG")
		if path == "" {
			path = filepath.Join(cwd, "config.yaml")
		}
		log.Printf("Reading configuration file from: %s", path)

		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("Failed to read the configuration file: %v", err)
		}

		if err := yaml.Unmarshal(data, &config); err != nil {
			log.Fatalf("Failed to unmarshal the configuration: %v", err)
		}
		log.Printf("Configuration loaded successfully")
	})
}

func GetMysqlCfg() model.MysqlCfg {
	loadConfig()
	return config.Mysql
}

func GetSystemCfg() model.SystemCfg {
	loadConfig()
	return config.System
}

func GetMqttCfg() model.MqttCfg {
	loadConfig()
	return config.Mqtt
}

func GetDmcCfg() model.DmcCfg {
	loadConfig()
	return config.Dmc
}
