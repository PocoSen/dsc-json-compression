package cbor_fastlz_dsc

import (
	"DSC_Middleware_Core/dsc/framework/model"
)

var c = model.NewDSCMethod(&dictSubstitution{}, &serialization{}, &compressionMethod{})

func Compress(jsonStr string, dict map[string]int) ([]byte, error) {
	return c.Compress(jsonStr, dict)
}

func Decompress(CompressedData []byte, dict map[string]int) (string, error) {
	return c.Decompress(CompressedData, dict)
}

func DynamicDecompressHeader(CompressedData []byte) (map[interface{}]interface{}, error) {
	return c.DynamicDecompressHeader(CompressedData)
}

func DynamicDecompressTail(replaced map[interface{}]interface{}, dict map[string]int) (string, error) {
	return c.DynamicDecompressTail(replaced, dict)
}
