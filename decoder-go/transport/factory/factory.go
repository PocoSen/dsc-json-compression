package factory

import (
	"DSC_Middleware_Core/transport/config"
	"fmt"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"net/http"
)

// HTTPClientWithConfig 新增封装结构体
type HTTPClientWithConfig struct {
	Client *http.Client
	Config config.HTTPConfig
}

type MQTTClientWithConfig struct {
	Client mqtt.Client
	Config config.MQTTConfig
}

var (
	httpInstance *httpClientPool
	mqttInstance *mqttClientPool
	onceHTTP     sync.Once
	onceMQTT     sync.Once
	mu           sync.RWMutex
)

type httpClientPool struct {
	clients []HTTPClientWithConfig // 修改为封装结构体
}

type mqttClientPool struct {
	clients []MQTTClientWithConfig // 修改为封装结构体
}

// GetHTTPClients 获取带配置的HTTP客户端
func GetHTTPClients(configPath string) ([]HTTPClientWithConfig, error) {
	onceHTTP.Do(func() {
		mu.Lock()
		defer mu.Unlock()

		cfg, err := config.LoadConfigRelativePath(configPath)
		if err != nil {
			panic(fmt.Sprintf("初始化HTTP客户端失败: %v", err))
		}

		var clients []HTTPClientWithConfig
		for _, httpCfg := range cfg.HTTP {
			client, err := HTTPClientFactory(httpCfg)
			if err != nil {
				fmt.Printf("创建HTTP客户端失败: %v\n", err)
				continue
			}
			clients = append(clients, HTTPClientWithConfig{
				Client: client,
				Config: httpCfg,
			})
		}

		httpInstance = &httpClientPool{
			clients: clients,
		}
	})

	if httpInstance == nil || len(httpInstance.clients) == 0 {
		return nil, fmt.Errorf("没有可用的HTTP客户端")
	}
	return httpInstance.clients, nil
}

// GetMQTTClients 获取带配置的MQTT客户端
func GetMQTTClients(configPath string) ([]MQTTClientWithConfig, error) {
	onceMQTT.Do(func() {
		mu.Lock()
		defer mu.Unlock()

		cfg, err := config.LoadConfigRelativePath(configPath)
		if err != nil {
			panic(fmt.Sprintf("初始化MQTT客户端失败: %v", err))
		}

		var clients []MQTTClientWithConfig
		for _, mqttCfg := range cfg.MQTT {
			client, err := MQTTClientFactory(mqttCfg)
			if err != nil {
				fmt.Printf("创建MQTT客户端失败: %v\n", err)
				continue
			}
			clients = append(clients, MQTTClientWithConfig{
				Client: client,
				Config: mqttCfg,
			})
		}

		mqttInstance = &mqttClientPool{
			clients: clients,
		}
	})

	if mqttInstance == nil || len(mqttInstance.clients) == 0 {
		return nil, fmt.Errorf("没有可用的MQTT客户端")
	}
	return mqttInstance.clients, nil
}

// 修改后的守护协程（示例处理MQTT）
func init() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				mu.RLock()
				if mqttInstance != nil {
					for _, item := range mqttInstance.clients {
						if !item.Client.IsConnected() {
							fmt.Printf("MQTT客户端 [%s] 断开连接，尝试重连...\n", item.Config.ClientID)
							if token := item.Client.Connect(); token.Wait() && token.Error() != nil {
								fmt.Printf("重连失败: %v\n", token.Error())
							} else {
								fmt.Printf("成功重连客户端: %s\n", item.Config.ClientID)
							}
						}
					}
				}
				mu.RUnlock()
			}
		}
	}()
}
