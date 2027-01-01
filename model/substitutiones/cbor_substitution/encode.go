package cbor_substitution

// Encode 函数 - 在编码时替换键（将 string 转为 int）
func Encode(data map[string]interface{}, dict map[string]int) map[interface{}]interface{} {
	if data == nil || dict == nil {
		return nil
	}

	// 处理替换：将 string 类型的 key 替换为 int 类型的 key
	return intRepString(dict, data)
}

// 辅助函数 - 处理数组
func intRepStringFromArr(dict map[string]int, dataArr []interface{}) []interface{} {
	result := make([]interface{}, 0)

	for _, obj := range dataArr {
		switch v := obj.(type) {
		case []interface{}:
			// 如果是数组 - 递归
			result = append(result, intRepStringFromArr(dict, v))
		case map[string]interface{}:
			// 若是JSON对象 - 递归
			result = append(result, intRepStringFromObj(dict, v))
		default:
			result = append(result, v)
		}
	}

	return result
}

// 辅助函数 - 处理对象
func intRepStringFromObj(dict map[string]int, dataObj map[string]interface{}) map[interface{}]interface{} {
	result := make(map[interface{}]interface{})

	for key, value := range dataObj {
		// 处理 key：将 string 类型的 key 替换为 int 类型;
		// key 一定是 string 类型
		var intKey interface{}
		if newKey, found := dict[key]; found {
			intKey = newKey
		} else {
			intKey = key // 如果找不到对应的替换，则保持原 key
		}

		// 处理 value
		switch v := value.(type) {
		case []interface{}:
			// 如果是数组 - 递归
			result[intKey] = intRepStringFromArr(dict, v)
		case map[string]interface{}:
			// 若是 JSON 对象 - 递归
			result[intKey] = intRepStringFromObj(dict, v)
		default:
			result[intKey] = value
		}
	}

	return result
}

// intRepString 函数 - 处理字典和数据：将 string 类型的 key 替换为 int 类型
func intRepString(dict map[string]int, data map[string]interface{}) map[interface{}]interface{} {
	result := make(map[interface{}]interface{})

	for key, value := range data {
		// 处理 key：将 string 类型的 key 替换为 int 类型;
		// key 一定是 string 类型
		var intKey interface{}
		if newKey, found := dict[key]; found {
			intKey = newKey
		} else {
			intKey = key // 如果找不到对应的替换，则保持原 key
		}

		// 处理 value
		switch v := value.(type) {
		case []interface{}:
			// 如果是数组 - 递归
			result[intKey] = intRepStringFromArr(dict, v)
		case map[string]interface{}:
			// 若是 JSON 对象 - 递归
			result[intKey] = intRepStringFromObj(dict, v)
		default:
			result[intKey] = value
		}
	}

	return result
}
