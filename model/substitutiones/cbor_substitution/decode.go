package cbor_substitution

import (
	"fmt"
	"github.com/fxamacker/cbor/v2"
	"reflect"
)

/*
	处理与CBOR有关的替换与逆替换操作
*/

func Decode(data map[interface{}]interface{}, dict map[string]int) map[string]interface{} {
	result := stringRepInt(convertMap(dict), data) //  result: map[string]interface{}
	return result
}

// convertMap 将 map[string]int 转换为 map[int]string
func convertMap(input map[string]int) map[int]string {
	// 创建一个新的 map[int]string
	converted := make(map[int]string)

	// 遍历原始 map，将每个键值对交换
	for key, value := range input {
		converted[value] = key
	}

	return converted
}

// 辅助函数 - 处理数组
func stringRepIntFromArr(dict map[int]string, dataArr []interface{}) []interface{} {
	result := make([]interface{}, 0)

	for _, obj := range dataArr {
		switch v := obj.(type) {
		case []interface{}:
			// 如果是数组 - 递归
			result = append(result, stringRepIntFromArr(dict, v))
		case map[interface{}]interface{}:
			// 若是对象 - 递归
			result = append(result, stringRepIntFromObj(dict, v))
		default:
			result = append(result, v)
		}
	}

	return result
}

// processKey 辅助函数 - 处理 key 类型
func processKey(dict map[int]string, key interface{}) string {
	switch k := key.(type) {
	case string:
		// 如果是 string 类型，直接返回
		return k
	case cbor.ByteString:
		// 如果是 cbor.ByteString，转为 string
		return string(k)
	case int, int8, int16, int32, int64:
		// 如果是有符号整数类型，使用 reflect.Value.Int()
		return dict[int(reflect.ValueOf(key).Int())]
	case uint, uint8, uint16, uint32, uint64:
		// 如果是无符号整数类型，使用 reflect.Value.Uint()
		return dict[int(reflect.ValueOf(key).Uint())]
	default:
		// 不支持的类型
		panic(fmt.Sprintf("StringRepInt Error: cannot process the type: %s", reflect.TypeOf(key).String()))
	}
}

// 辅助函数 - 处理对象
func stringRepIntFromObj(dict map[int]string, dataObj map[interface{}]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	for key, value := range dataObj {
		// 先处理 key
		stringKey := processKey(dict, key)

		// 在处理 Value
		switch v := value.(type) {
		case []interface{}:
			// 如果是数组 - 递归
			result[stringKey] = stringRepIntFromArr(dict, v)
		case map[interface{}]interface{}:
			// 若是对象 - 递归
			result[stringKey] = stringRepIntFromObj(dict, v)
		default:
			result[stringKey] = value
		}
	}

	return result
}

// StringRepInt 函数 - 处理字典和数据
func stringRepInt(dict map[int]string, data map[interface{}]interface{}) map[string]interface{} {
	if dict == nil || data == nil {
		return nil
	}
	result := make(map[string]interface{})

	for key, value := range data {
		// 先处理 key
		stringKey := processKey(dict, key)

		switch v := value.(type) {
		case []interface{}:
			// 如果是数组 - 递归
			result[stringKey] = stringRepIntFromArr(dict, v)
		case map[interface{}]interface{}:
			// 若是对象 - 递归
			result[stringKey] = stringRepIntFromObj(dict, v)
		default:
			result[stringKey] = value
		}
	}

	return result
}
