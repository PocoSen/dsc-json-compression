package model

type MqttReport struct {
	Topic     string `json:"topic" binding:"required"`
	ClientID  string `json:"clientid" binding:"required"`
	Payload   []byte `json:"payload" binding:"required"`
	Timestamp int64  `json:"timestamp" binding:"required"`
}

type MqttReportPush struct {
	Topic     string `json:"topic" binding:"required"`
	ClientID  string `json:"clientid" binding:"required"`
	Payload   string `json:"payload" binding:"required"`
	Timestamp int64  `json:"timestamp" binding:"required"`
}
