package flws

import (
	"fmt"
	"sort"
)

// ComputerTable 行单元
type ComputerTable struct {
	Key        []string
	Count      []int64   // 计数
	Length     []int     // 长度
	NormCount  []float64 // 归一化
	NormLength []float64 // 归一化
	Flws       []float64 // FLWS评分
	Rank       []int     // 内部排名
}

// NewComputerTable 创建新计算表
func NewComputerTable(ct map[string]int64) *ComputerTable {
	res := &ComputerTable{
		Key:    make([]string, 0),
		Count:  make([]int64, 0),
		Length: make([]int, 0),
	}

	for k, v := range ct {
		res.Key = append(res.Key, k)
		res.Count = append(res.Count, v)
		res.Length = append(res.Length, len(k))
	}

	// 创建索引数组
	indexes := make([]int, len(res.Key))
	for i := range indexes {
		indexes[i] = i
	}

	// 根据 Key 排序，使用字典顺序
	sort.SliceStable(indexes, func(i, j int) bool {
		return res.Key[indexes[i]] < res.Key[indexes[j]]
	})

	// 根据排序后的索引同步排序 Count 和 Length
	sortedKey := make([]string, len(res.Key))
	sortedCount := make([]int64, len(res.Count))
	sortedLength := make([]int, len(res.Length))

	for i, idx := range indexes {
		sortedKey[i] = res.Key[idx]
		sortedCount[i] = res.Count[idx]
		sortedLength[i] = res.Length[idx]
	}

	// 更新 ComputerTable 中的字段
	res.Key = sortedKey
	res.Count = sortedCount
	res.Length = sortedLength

	return res
}

// 获取表关键字长度
func (t *ComputerTable) len() int {
	return len(t.Key)
}

// GetFlwsTable 获取FLWS计算表
// 返回计算完成的 FLWS计算表
func GetFlwsTable(ct map[string]int64, w float64) (*ComputerTable, error) {
	// w := 0.9 /* 经验取值$w = 0.66$  1.0 完全使用频次 ： 0.0 完全使用长度 */
	if w < 0 || w > 1 {
		return nil, fmt.Errorf("w must be between 0 and 1")
	}
	//fmt.Printf("{\"message\": \"flws_w was set\", \"w\": %f}\n", w)

	table := NewComputerTable(ct)

	//fmt.Println("NewComputerTable", table)

	// 对Count数组进行BoxCox变换
	T, err := OptimizedBoxCoxTransfer(table.Count)
	if err != nil {
		return nil, err
	}

	//fmt.Println("\nT", T)

	// 为 频次 与 长度 进行ZScore归一化
	X, Y := CalculateZScores(T), CalculateZScores(table.Length)
	//fmt.Println("X", X)
	//fmt.Println("Y", Y)

	// 计算频长加权评分
	Z := make([]float64, len(X))
	for i := 0; i < len(Z); i++ {
		Z[i] = w*X[i] + (1-w)*Y[i] // X: 频次 Y：长度
	}
	//fmt.Println("Z", Z)
	//fmt.Println("K", table.Key)

	table.NormLength = Y
	table.NormCount = X
	table.Flws = Z

	//fmt.Println("table key", table.Key)

	// 使用稳定排序并考虑处理重复值
	table.Rank = IndexedSortExpend(Z, Y, X) // 依据Rank进行排名

	return table, nil
}

// ExportDict 导出map[string]int 也就是 关键字:排名 也就是 字典
// ct CountTable 每个键的次数Map，例如：[<"key": 12>,<"key":"count">]
func ExportDict(ct map[string]int64, w float64) (map[string]int, error) {
	table, err := GetFlwsTable(ct, w)
	if err != nil {
		return nil, err
	}

	res := make(map[string]int)
	for i := 0; i < table.len(); i++ {
		res[table.Key[i]] = table.Rank[i]
	}

	return res, nil
}
