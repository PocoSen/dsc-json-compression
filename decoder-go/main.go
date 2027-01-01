package main

import (
	"DSC_Middleware_Core/config"
	"DSC_Middleware_Core/controller"
	"github.com/gin-gonic/gin"
	"log"
)

func main() {
	// 创建一个Gin路由器
	r := gin.Default()

	// 定义路由
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":    "Welcome To CF-DSC Middleware Core Based Gin😊",
			"statusCode": 200,
		})
	})

	// 接收压缩数据
	r.POST("/emqx/report", controller.EmqxReport())

	// 查询现行的压缩字典
	r.GET("/dict/key", controller.GetKeyDict())

	// 查询当前的计数表
	r.GET("/dict/count", controller.GetCountDict())

	// 以给定的权重重新生成字典
	r.PUT("/dict/update/:w", controller.UpdateKeyDict())

	// 启动Gin应用程序
	err := r.Run(":" + config.GetSystemCfg().Addr)
	if err != nil {
		log.Panic("服务启动失败：", err.Error())
		return
	}
}
