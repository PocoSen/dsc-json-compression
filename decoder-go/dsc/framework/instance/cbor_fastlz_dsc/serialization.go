package cbor_fastlz_dsc

import (
	"DSC_Middleware_Core/dsc/framework/model/serializationes/cbor"
)

type serialization struct{}

func (s *serialization) Encode(data map[interface{}]interface{}) ([]byte, error) {
	return cbor.Encode(data)
}

func (s *serialization) Decode(data []byte) (map[interface{}]interface{}, error) {
	return cbor.Decode(data)
}
