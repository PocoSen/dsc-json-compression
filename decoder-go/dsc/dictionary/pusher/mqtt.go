package pusher

import (
	"DSC_Middleware_Core/config"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"log"
	"sync"
)

type Client struct {
	MqttClient mqtt.Client
	mutex      sync.Mutex
}

var mqttClient *Client = nil

var messagePubHandler mqtt.MessageHandler = func(client mqtt.Client, msg mqtt.Message) {
	log.Printf("MQTT Received message: %s from topic: %s\n", msg.Payload(), msg.Topic())
}

var connectHandler mqtt.OnConnectHandler = func(client mqtt.Client) {
	log.Println("MQTT Connected")
}

var connectLostHandler mqtt.ConnectionLostHandler = func(client mqtt.Client, err error) {
	log.Printf("MQTT Connect lost: %v", err)
}

func NewMqttClient() (*Client, error) {
	if mqttClient != nil {
		return mqttClient, nil
	}

	mqttClient = &Client{}
	mqttClient.mutex.Lock() // 加锁以确保线程安全
	defer mqttClient.mutex.Unlock()

	broker := config.GetMqttCfg().Host
	port := config.GetMqttCfg().Port

	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s:%d", broker, port))
	opts.SetClientID("CF-DSC Decoder")
	opts.SetUsername(config.GetMqttCfg().Username)
	opts.SetPassword(config.GetMqttCfg().Password)

	opts.SetDefaultPublishHandler(messagePubHandler)
	opts.OnConnect = connectHandler
	opts.OnConnectionLost = connectLostHandler

	mqttClient.MqttClient = mqtt.NewClient(opts)
	if token := mqttClient.MqttClient.Connect(); token.Wait() && token.Error() != nil {
		return nil, token.Error() // 返回错误而不是 panic
	}

	return mqttClient, nil
}

func (client *Client) DistributeDict(clientId string, distributionPackage string) {
	client.mutex.Lock() // 加锁以确保线程安全
	defer client.mutex.Unlock()

	if mqttClient == nil {
		if _, err := NewMqttClient(); err != nil {
			log.Println("Failed to create MQTT client:", err)
			return
		}
	}

	// clientId
	devicesTopic := "/dsc/d/" + clientId

	// 发布
	client.MqttClient.Publish(devicesTopic, 0, false, distributionPackage)
}

func (client *Client) Publish(topic string, qos byte, payload interface{}) {
	// 发布
	client.MqttClient.Publish(topic, qos, false, payload)
}
