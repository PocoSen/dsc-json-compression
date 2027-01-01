package transport

import (
	"DSC_Middleware_Core/model"
	"DSC_Middleware_Core/transport/factory"
	"github.com/goccy/go-json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var configPath = "clients.yaml"

func Sent(mqttMsg model.MqttReport) {
	// 重定位MQTT主题
	mqttMsg.Topic = strings.TrimPrefix(mqttMsg.Topic, "/dsc/p/")

	httpClients, err := factory.GetHTTPClients(configPath)
	if err != nil {
		panic(err)
	}

	// HTTP 推送
	for _, hc := range httpClients {
		go func(client factory.HTTPClientWithConfig) {
			httpPost(&client, mqttMsg)
		}(hc) // 将当前值传递给匿名函数
	}

	mqttClients, err := factory.GetMQTTClients(configPath)
	if err != nil {
		panic(err)
	}

	// MQTT 推送
	for _, mc := range mqttClients {
		go func(client factory.MQTTClientWithConfig) {
			mqttPublish(&client, mqttMsg)
		}(mc) // 将当前值传递给匿名函数
	}
}

func httpPost(hc *factory.HTTPClientWithConfig, mqttMsg model.MqttReport) {
	url := hc.Config.URL + ":" + strconv.Itoa(hc.Config.Port)
	contentType := "application/json"

	mqttPush := model.MqttReportPush{
		Topic:     mqttMsg.Topic,
		ClientID:  mqttMsg.ClientID,
		Payload:   string(mqttMsg.Payload),
		Timestamp: mqttMsg.Timestamp,
	}

	// 转换为紧凑型JSON
	jsonBody, err := json.Marshal(mqttPush)
	if err != nil {
		log.Println("jsonBody 编码错误:", err)
		return
	}

	// 构造请求体
	body := strings.NewReader(string(jsonBody))

	// 发起POST请求
	resp, err := hc.Client.Post(url, contentType, body)
	if err != nil {
		log.Printf("请求 %s 失败: %v", url, err)
		return
	}
	defer resp.Body.Close() // 确保关闭响应体

	// 可选：读取响应内容
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("读取响应失败: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("%v, 未收到请求回复: %v", body, err)
		log.Printf("HTTP Client Config: %+v\n响应状态: %s\n响应内容: %s\n",
			hc.Config,
			resp.Status,
			string(respBody),
		)
	}
}

func mqttPublish(mc *factory.MQTTClientWithConfig, mqttMsg model.MqttReport) {
	topic := mc.Config.Topic
	qos := mc.Config.QoS

	mqttPush := model.MqttReportPush{
		Topic:     mqttMsg.Topic,
		ClientID:  mqttMsg.ClientID,
		Payload:   string(mqttMsg.Payload),
		Timestamp: mqttMsg.Timestamp,
	}

	// 转换为紧凑型JSON
	jsonBody, err := json.Marshal(mqttPush)
	if err != nil {
		log.Println("jsonBody 编码错误:", err)
		return
	}

	// 发布消息并等待确认
	token := mc.Client.Publish(topic, byte(qos), true, jsonBody)
	if !token.WaitTimeout(3 * time.Second) {
		log.Println("MQTT 发布操作超时: ", mqttMsg)
	}

	if err := token.Error(); err != nil {
		log.Println(mqttMsg, " ,MQTT发布失败: ", err)
	}
}
