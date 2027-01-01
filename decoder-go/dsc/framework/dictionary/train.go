package dictionary

import (
	"DSC_Middleware_Core/dsc/framework/dictionary/flws"
	"fmt"
)

// GetDictionary 通过 FLWS 构建 Dictionary
// dataset JSON字符串对象数组
// flwsWeight FLWS算法的权重 输入范围: [0,1]；
// 返回：字典 map[string]int
func GetDictionary(dataset []map[string]interface{}, flwsWeight float64) (map[string]int, error) {
	if !(0 <= flwsWeight && flwsWeight <= 1) {
		panic("flwsWeight illegal") // 输入合法性校验
	}
	countTable := CountKeyFrequent(dataset)

	return flws.ExportDict(countTable, flwsWeight)
}

// Train 在数据集中搜索出最大压缩比的字典
// dataset JSON字符串对象数组
// en 与 de 为相匹配的压缩与解压缩函数
// 返回：字典 map[string]int 这也是一种JSON对象
func Train(dataset []map[string]interface{}, en CompressMethod, de DecompressMethod) (map[string]int, error) {
	// 构建Key统计表
	w, maxSpaceSaving := optimizeSolve(dataset, en, de)
	fmt.Println("Best Weight", w, "maxSpaceSaving", maxSpaceSaving)
	return GetDictionary(dataset, w)
}
