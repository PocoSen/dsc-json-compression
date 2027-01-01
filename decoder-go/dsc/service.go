package dsc

import (
	"DSC_Middleware_Core/config"
	"DSC_Middleware_Core/dsc/dictionary"
	"DSC_Middleware_Core/dsc/frame"
	DscFrameWork "DSC_Middleware_Core/dsc/framework"
	"DSC_Middleware_Core/dsc/model"
	"log"
	"strings"
)

var isMqttRepublish = config.GetDmcCfg().MqttRepublish

// Parse 对Frame进行解析 返回解压结果 并依据错误类型下发字典
func Parse(dscMsg *model.DSCMessage) (string, error) {
	// 传输帧解析
	err := frame.Parse(dscMsg)
	if err != nil {
		e := err.Error()

		// 判断 e 中是否包含 "version get error", 通过版本号获取校验码需下发压缩字典
		// 下发 （版本，校验码），全量更新
		if strings.Contains(e, "version get error") {
			dictionary.DistributeDictionary(dscMsg)
		}

		log.Panic("frame parse error", err)
	}

	// 数据解压缩
	decompress, err := DscFrameWork.Decompress(dscMsg)
	if err != nil {
		// 数据解压出错需字典同步
		dictionary.DistributeDictionary(dscMsg)
		log.Panic("decompress error", err)
	}

	// 未编码下发
	if len(dscMsg.UnCodeKeys) > 0 {
		dictionary.DistributeDictionary(dscMsg)
	}

	if isMqttRepublish == true {
		dictionary.RePublish(dscMsg, decompress)
	}

	log.Printf("decompress: %v\n", decompress)

	return decompress, nil
}

// SwitchNewDict 切换到新Dict
func SwitchNewDict(w float64) error {
	err := dictionary.GenerateNewDict(w)
	if err != nil {
		log.Println(err)
		return err
	}
	return nil
}

// GetDictTableGroup 获取 GetDictTableGroup 副本
func GetDictTableGroup() (map[string]interface{}, error) {
	return dictionary.GetDictTableGroup()
}

// GetCountTable 获取 GetCountTable 副本
func GetCountTable() (map[string]int64, error) {
	return dictionary.GetCountTable()
}
