package msgpack_snappy_dsc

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
