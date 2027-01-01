package controller

import (
	"DSC_Middleware_Core/dsc"
	dscMsgModel "DSC_Middleware_Core/dsc/model"
	"DSC_Middleware_Core/model"
	"DSC_Middleware_Core/transport"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
)

func EmqxReport() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req model.MqttReport
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			log.Panic("body parse error: ", err.Error())
			return
		}

		log.Println("ClientID:", req.ClientID)
		log.Println("Topic:", req.Topic)
		log.Println("Timestamp:", req.Timestamp)
		log.Printf("Payload: %02X\n", req.Payload)

		// 构造消息体
		dscMsg := dscMsgModel.DSCMessage{
			MqttReport: req,
		}

		// 进行DSC解析
		parse, err := dsc.Parse(&dscMsg)
		if err != nil {
			log.Panic("dsc parse error", err)
			return
		}
		log.Println("EmqxReport:", parse)

		req.Payload = []byte(parse)
		transport.Sent(req)

		c.JSON(200, gin.H{
			"message":    "ok",
			"statusCode": 200,
		})
	}
}
