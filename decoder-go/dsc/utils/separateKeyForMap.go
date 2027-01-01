package utils

import (
	"github.com/fxamacker/cbor/v2"
	"log"
	"reflect"
)

// 辅助函数 - 对JSON数组的递归获取Key
func separateKeyFromArr(jsonArr []interface{}, intKeys *[]int64, stringKeys *[]string) {
	for _, obj := range jsonArr {
		switch v := obj.(type) {
		case []interface{}:
			//  如果是数组 - 递归
			separateKeyFromArr(v, intKeys, stringKeys)
		case map[interface{}]interface{}:
			// 若是对象 - 递归
			separateKeyFromObj(v, intKeys, stringKeys)
		}
	}
}

// 辅助函数 - 对JSON对象的递归获取Key
func separateKeyFromObj(jsonObj map[interface{}]interface{}, intKeys *[]int64, stringKeys *[]string) {
	for key, value := range jsonObj {
		// 对Key进行抽取
		if reflect.TypeOf(key).Kind() == reflect.Uint64 { // 若是整型
			// 说明已经抽取完成, 直接跳过
			//continue 不能continue, 因为key不用处理了, 但是value需要处理
			*intKeys = append(*intKeys, int64(key.(uint64)))
		} else if reflect.TypeOf(key) == reflect.TypeOf(cbor.ByteString("")) { // 若是字符串
			// 存入列表中
			*stringKeys = append(*stringKeys, string(key.(cbor.ByteString))) // 需要断言为 cbor.ByteString) 类型
		} else {
			log.Panic("ExtractKey Error: Unknown Type for ", reflect.TypeOf(key))
		} // End If

		switch v := value.(type) {
		case []interface{}:
			//  如果是数组 - 递归
			separateKeyFromArr(v, intKeys, stringKeys)
		case map[interface{}]interface{}:
			// 若是对象 - 递归
			separateKeyFromObj(v, intKeys, stringKeys)
		}
	}
}

// SeparateKey 	 抽取Map中的所有Key, 返回 由 intKeys []int , stringKeys []string
func SeparateKey(report map[interface{}]interface{}) ([]int64, []string) {
	if report == nil {
		return nil, nil
	}

	intKeys := make([]int64, 0)
	stringKeys := make([]string, 0)

	for key, value := range report {
		// 对Key进行抽取
		if reflect.TypeOf(key).Kind() == reflect.Uint64 { // 若是整型
			intKeys = append(intKeys, int64(key.(uint64)))
			// 说明已经抽取完成, 直接跳过
			//continue 不能continue, 因为key不用处理了, 但是value需要处理
		} else if reflect.TypeOf(key) == reflect.TypeOf(cbor.ByteString("")) { // 若是字符串
			// 存入列表中
			stringKeys = append(stringKeys, string(key.(cbor.ByteString))) // 需要断言为 cbor.ByteString) 类型
		} else {
			log.Panic("ExtractKey Error: Unknown Type for ", reflect.TypeOf(key))
		} // End If

		// 还需递归的对子节点进行处理
		switch v := value.(type) {
		case []interface{}:
			//  如果是数组 - 递归
			separateKeyFromArr(v, &intKeys, &stringKeys)
		case map[interface{}]interface{}:
			// 若是对象 - 递归
			separateKeyFromObj(v, &intKeys, &stringKeys)
		}
	}

	return intKeys, stringKeys
}
