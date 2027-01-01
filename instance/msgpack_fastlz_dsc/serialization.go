package msgpack_fastlz_dsc

import (
	"dscModel/model/serializationes/msgpack"
)

type serialization struct{}

func (s *serialization) Encode(data map[interface{}]interface{}) ([]byte, error) {
	return msgpack.Encode(data)
}

func (s *serialization) Decode(data []byte) (map[interface{}]interface{}, error) {
	return msgpack.Decode(data)
}
