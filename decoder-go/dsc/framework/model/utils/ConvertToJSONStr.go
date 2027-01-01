package utils

import (
	"github.com/goccy/go-json"
)

// convertMap recursively converts a map[string]interface{} to a map[string]interface{}
// 这个是解析映射函数 处理CBOR中的各种类型, 类各种类型进行解析
func convertMap(input map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	for k, v := range input {
		// Handle different types of values
		switch value := v.(type) {
		case map[string]interface{}:
			result[k] = convertMap(value) // Recursively convert nested maps
		case []interface{}:
			result[k] = convertSlice(value) // Handle slices
		case []uint8:
			result[k] = string(value)
		default:
			result[k] = value
		}
	}

	return result
}

// convertSlice recursively converts each item in slice
func convertSlice(input []interface{}) []interface{} {
	for i, v := range input {
		switch value := v.(type) {
		case map[string]interface{}:
			input[i] = convertMap(value)
		case []interface{}:
			input[i] = convertSlice(value)
		}
	}
	return input
}

// ConvertToJSONStr converts a map[string]interface{} to a JSON string
func ConvertToJSONStr(input map[string]interface{}) (string, error) {
	convertedMap := convertMap(input)
	jsonData, err := json.Marshal(convertedMap)
	if err != nil {
		return "", err
	}
	return string(jsonData), nil
}
