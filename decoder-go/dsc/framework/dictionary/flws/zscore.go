package flws

import (
	"gonum.org/v1/gonum/stat"
	"reflect"
)

// Numeric 通用接口
type Numeric interface{}

// 将[]int或[]float64转换为[]float64
func toFloat64Slice(data interface{}) []float64 {
	v := reflect.ValueOf(data)
	if v.Kind() != reflect.Slice {
		panic("Input data is not a slice")
	}

	floatData := make([]float64, v.Len())
	for i := 0; i < v.Len(); i++ {
		floatData[i] = v.Index(i).Convert(reflect.TypeOf(float64(0))).Float()
	}
	return floatData
}

// CalculateZScores 计算 Z-Score 的通用函数
func CalculateZScores(data interface{}) []float64 {
	floatData := toFloat64Slice(data)
	mean := stat.Mean(floatData, nil)
	dev := stat.StdDev(floatData, nil)

	// 如果标准差为 0，返回全 0 数组
	if dev == 0 {
		return make([]float64, len(floatData))
	}

	zScores := make([]float64, len(floatData))
	for i, x := range floatData {
		zScores[i] = (x - mean) / dev
	}

	return zScores
}
