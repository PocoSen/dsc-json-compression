package cbor

import (
	"bytes"
	"fmt"
	"github.com/fxamacker/cbor/v2"
)

func Decode(data []byte) (map[interface{}]interface{}, error) {
	decOptions := cbor.DecOptions{
		ByteStringToString: cbor.ByteStringToStringAllowed, // 这个没有起作用似乎?!
	}

	decMode, err := decOptions.DecMode()
	if err != nil {
		return nil, err
	}

	var decoded map[interface{}]interface{}
	decoder := decMode.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&decoded)
	if err != nil {
		return nil, err
	}
	return decoded, nil
}

// Encode 将 map[interface{}]interface{} 编码为 CBOR 格式
func Encode(data map[interface{}]interface{}) ([]byte, error) {
	// 使用 Canonical 编码选项
	encOptions := cbor.CanonicalEncOptions()

	// 可以根据需要修改编码选项
	encOptions.Time = cbor.TimeUnix // 设置时间为 Unix 时间戳模式

	// 创建 EncMode，传递不可变的编码选项
	encMode, err := encOptions.EncMode()
	if err != nil {
		return nil, fmt.Errorf("failed to create encoding mode: %v", err)
	}

	// 使用编码模式进行编码
	var buf bytes.Buffer
	encoder := encMode.NewEncoder(&buf)
	err = encoder.Encode(data)
	if err != nil {
		return nil, fmt.Errorf("failed to encode data: %v", err)
	}

	// 返回编码后的数据
	return buf.Bytes(), nil
}
