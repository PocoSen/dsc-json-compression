package DscFrameWork

import (
	"DSC_Middleware_Core/dsc/dictionary"
	cfdsc "DSC_Middleware_Core/dsc/framework/instance/cbor_fastlz_dsc"
	"DSC_Middleware_Core/dsc/model"
	"DSC_Middleware_Core/dsc/utils"
	"errors"
	"log"
)

func Decompress(msg *model.DSCMessage) (string, error) {
	// 解压缩前置操作
	plainText := msg.PlainText
	decompressHeader, err := cfdsc.DynamicDecompressHeader(plainText)
	if err != nil {
		return "", errors.New("decompressHeader failed: " + err.Error())
	}

	// 分离已编码键与未编码键
	intKeys, stringKeys := utils.SeparateKey(decompressHeader)
	log.Println("intKeys:", intKeys, "stringKeys:", stringKeys)

	// 保存未编码键
	msg.UnCodeKeys = stringKeys

	// 查询压缩字典
	dict, err := dictionary.GetDictionary(msg.Frame.Version, intKeys, stringKeys)
	if err != nil {
		return "", errors.New("get dictionary failed: " + err.Error())
	}

	// 解压收尾操作
	decompress, err := cfdsc.DynamicDecompressTail(decompressHeader, dict)
	if err != nil {
		return "", errors.New("decompressTail failed: " + err.Error())
	}
	log.Printf("decompress: %v\n", decompress)

	return decompress, nil
}
