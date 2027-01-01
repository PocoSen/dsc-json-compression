package dictionary

// 辅助函数 - 对JSON数组
func countKeyFromArr(jsonArr []interface{}, countMap map[string]int64) {
	for _, obj := range jsonArr {
		switch v := obj.(type) {
		case []interface{}:
			//  如果是数组 - 递归
			countKeyFromArr(v, countMap)
		case map[string]interface{}:
			// 若是对象 - 递归
			countKeyFromObj(v, countMap)
		}
	}
}

// 辅助函数 - 对JSON对象
func countKeyFromObj(jsonObj map[string]interface{}, countMap map[string]int64) {
	for key, value := range jsonObj {
		// 1.统计 key 值
		countMap[key]++

		// 2.处理可递归的对象
		switch v := value.(type) {
		case []interface{}:
			//  处理数组
			countKeyFromArr(v, countMap)
		case map[string]interface{}:
			//  处理对象
			countKeyFromObj(v, countMap)
		}
	}
}

// CountKeyFrequent 统计JSON数组中 Key出现的次数
func CountKeyFrequent(dataset []map[string]interface{}) map[string]int64 {
	countMap := make(map[string]int64)

	// 依次处理每一个JSON
	for _, jsonObj := range dataset {
		countKeyFromObj(jsonObj, countMap)
	}

	// 对所有的key进行归并统计
	return countMap
}
