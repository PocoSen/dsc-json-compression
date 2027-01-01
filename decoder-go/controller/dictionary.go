package controller

import (
	"DSC_Middleware_Core/dsc"
	"github.com/gin-gonic/gin"
	"strconv"
)

// UpdateKeyDict 获取 KeyDict
func UpdateKeyDict() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从路径参数中解析出 w
		wStr := c.Param("w")

		// 将 w 从字符串转换为 float64
		w, err := strconv.ParseFloat(wStr, 64)
		if err != nil {
			c.JSON(400, gin.H{
				"message":    "无效的参数，w 必须是一个有效的浮点数",
				"statusCode": 400,
				"error":      err.Error(),
			})
			return
		}

		// 更新服务器中的资源
		err = dsc.SwitchNewDict(w)
		if err != nil {
			c.JSON(500, gin.H{
				"message":    "更新失败",
				"statusCode": 500,
				"error":      err.Error(),
			})
			return
		}

		// 成功返回信息
		c.JSON(200, gin.H{
			"message":    "更新成功",
			"statusCode": 200,
		})
	}
}

// GetKeyDict 获取KeyDict
func GetKeyDict() gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dsc.GetDictTableGroup()
		if err != nil {
			// 成功返回分页信息和查询的结果
			c.JSON(200, gin.H{
				"message":    "error: " + err.Error(),
				"statusCode": 500,
			})
			return
		}

		// 成功返回分页信息和查询的结果
		c.JSON(200, gin.H{
			"message":    "ok",
			"statusCode": 200,
			"data":       data,
		})
	}
}

func GetCountDict() gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dsc.GetCountTable()
		if err != nil {
			c.JSON(200, gin.H{
				"message":    "error: " + err.Error(),
				"statusCode": 501,
			})
			return
		}

		c.JSON(200, gin.H{
			"message":    "ok",
			"statusCode": 200,
			"data":       data,
		})
	}
}
