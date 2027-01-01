package pusher

import (
	"DSC_Middleware_Core/dsc/model"
	"log"
)

func DistributeDict(message model.DSCMessage, distributionPackage string) {
	client, err := NewMqttClient()
	if err != nil {
		log.Panic("get mqtt client failed: ", err.Error())
	}

	clientId := message.MqttReport.ClientID
	client.DistributeDict(clientId, distributionPackage)
}
