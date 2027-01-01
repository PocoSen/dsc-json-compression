package msgpack

import (
	"fmt"
	"github.com/goccy/go-json" // 导入 go-json 库
	"reflect"
	"testing"
)

// printMap 递归打印 map 的键、值及其类型
func printMap(prefix string, data map[interface{}]interface{}) {
	fmt.Println(prefix, "开始打印:")
	for k, v := range data {
		fmt.Printf("key 类型: %s, 数据: %v\n", reflect.TypeOf(k), k)
		fmt.Printf("value 类型: %s, 数据: %v\n", reflect.TypeOf(v), v)

		// 如果值是嵌套的 map，则递归打印子节点
		if nestedMap, ok := v.(map[interface{}]interface{}); ok {
			printMap(fmt.Sprintf("%s -> 子节点", prefix), nestedMap)
		}
	}
}

func TestPack(t *testing.T) {
	originalData := map[interface{}]interface{}{
		1:     "我爱你亲爱的祖国", // 键明确为字符串
		"1":   "闪光弹",
		"arr": []interface{}{"c", 2, "c", nil},
		"obj": map[interface{}]interface{}{2: "不如跳舞"}, // 键明确为字符串
	}

	originalData = map[interface{}]interface{}{
		1: "我爱你亲爱的祖国",                             // 键明确为字符串
		2: map[interface{}]interface{}{2: "不如跳舞"}, // 键明确为字符串
	}

	b, err := Encode(originalData)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(string(b))
	fmt.Printf("%0X\n", b)

	a, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(a)

	// 打印顶层键值的类型和数据，并递归处理子节点
	printMap("顶层节点", a)

	fmt.Println(originalData)
}

// TestEncodeDecode 用于测试 Encode 和 Decode 函数
func TestEncodeDecode(t *testing.T) {
	originalData := map[interface{}]interface{}{
		1:           "我爱你亲爱的祖国", // 键明确为字符串
		"s1":        "闪光弹",
		"arr":       []interface{}{"c", 2, "c", nil},
		"obj":       map[interface{}]interface{}{2: "不如跳舞"}, // 键明确为字符串
		"singleArr": []interface{}{2},
	}

	// 编码原始数据
	encodedData, err := Encode(originalData)
	if err != nil {
		t.Fatalf("Error encoding data: %v", err)
	}
	t.Logf("Encoded data: %0X", encodedData)

	// 解码编码后的数据
	decodedData, err := Decode(encodedData)
	if err != nil {
		t.Fatalf("Error decoding data: %v", err)
	}

	// 将原始数据和解码后的数据转换为 JSON 字符串
	originalJSON, err := toJSON(originalData)
	if err != nil {
		t.Fatalf("Error marshaling original data to JSON: %v", err)
	}

	decodedJSON, err := toJSON(decodedData)
	if err != nil {
		t.Fatalf("Error marshaling decoded data to JSON: %v", err)
	}

	// 比较编码前后数据的 JSON 字符串是否一致
	if originalJSON != decodedJSON {
		t.Errorf("Decoded data does not match original data.\nOriginal: %s\nDecoded: %s", originalJSON, decodedJSON)
	}

	// 输出编码和解码的一些性能信息
	fmt.Printf("Encoded Data Size: %d bytes\n", len(encodedData))
	fmt.Printf("Decoded Data: %s\n", decodedJSON)
}

// toJSON 将 interface{} 类型的数据转换为 JSON 字符串
func toJSON(data interface{}) (string, error) {
	// 递归将 map[interface{}]interface{} 转换为 map[string]interface{}
	convertedData, err := convertMapKeysToString(data)
	if err != nil {
		return "", err
	}

	// 使用 go-json 的 Marshal 函数将数据转换为 JSON 字符串
	bytesData, err := json.Marshal(convertedData)
	if err != nil {
		return "", err
	}
	return string(bytesData), nil
}

// convertMapKeysToString 将 map[interface{}]interface{} 转换为 map[string]interface{}
func convertMapKeysToString(data interface{}) (interface{}, error) {
	switch v := data.(type) {
	case map[interface{}]interface{}:
		// 将 map[interface{}]interface{} 转换为 map[string]interface{}
		convertedMap := make(map[string]interface{})
		for key, value := range v {
			strKey, ok := key.(string)
			if !ok {
				// CBOR/MsgPack 整数键解码后为整型（如 uint64/int），统一按字符串形式参与 JSON 比较
				strKey = fmt.Sprint(key)
			}
			convertedValue, err := convertMapKeysToString(value)
			if err != nil {
				return nil, err
			}
			convertedMap[strKey] = convertedValue
		}
		return convertedMap, nil
	case []interface{}:
		// 递归处理数组
		convertedArray := make([]interface{}, len(v))
		for i, item := range v {
			var err error
			convertedArray[i], err = convertMapKeysToString(item) // 这里需要使用 err 变量
			if err != nil {
				return nil, err
			}
		}
		return convertedArray, nil
	default:
		// 其他类型不需要转换，直接返回
		return v, nil
	}
}
