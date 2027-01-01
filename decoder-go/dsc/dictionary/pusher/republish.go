package pusher

import (
	"DSC_Middleware_Core/dsc/model"
	"log"
	"strings"
)

func RePublish(message model.DSCMessage, phrasedPayload interface{}) {
	client, err := NewMqttClient()
	if err != nil {
		log.Panic("get mqtt client failed: ", err.Error())
	}

	topic := strings.TrimPrefix(message.MqttReport.Topic, "/dsc/p/")

	client.Publish(topic, 0, phrasedPayload)
}
