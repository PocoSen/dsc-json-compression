package msgpack

import (
	"github.com/shamaton/msgpack/v2"
)

func Encode(data map[interface{}]interface{}) ([]byte, error) {
	return msgpack.Marshal(data)
}

func Decode(data []byte) (map[interface{}]interface{}, error) {
	var res map[interface{}]interface{}
	err := msgpack.Unmarshal(data, &res)
	if err != nil {
		return nil, err
	}
	return res, nil
}
