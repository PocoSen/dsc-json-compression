package model

import (
	"DSC_Middleware_Core/model"
)

type DSCMessage struct {
	model.MqttReport
	Frame
	PlainText  []byte // 负载
	UnCodeKeys []string
}
