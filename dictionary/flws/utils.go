package flws

import "sort"

// IndexedSort 对浮点数组进行索引排序并返回排名数组
func IndexedSort(arr []float64) []int {
	n := len(arr)
	indexedArr := make([]int, n)
	ordArr := make([]int, n)

	// 初始化索引数组
	for i := range indexedArr {
		indexedArr[i] = i
	}

	// 使用索引数组对原数组进行排序
	sort.Slice(indexedArr, func(i, j int) bool {
		return arr[indexedArr[i]] > arr[indexedArr[j]]
	})

	// 对索引进行编号
	for i, idx := range indexedArr {
		ordArr[idx] = i
	}

	return ordArr
}

func IndexedSortExpend(score []float64, fre []float64, length []float64) []int {
	n := len(score)
	indexedArr := make([]int, n)
	ordArr := make([]int, n)

	// 初始化索引数组
	for i := range indexedArr {
		indexedArr[i] = i
	}

	// 使用索引数组对原数组进行排序
	sort.Slice(indexedArr, func(i, j int) bool {
		// 按照 score 排序，score 值大的排在前面
		if score[indexedArr[i]] != score[indexedArr[j]] {
			return score[indexedArr[i]] > score[indexedArr[j]]
		}
		// 如果 score 相同，按照 fre 排序，fre 值大的排在前面
		if fre[indexedArr[i]] != fre[indexedArr[j]] {
			return fre[indexedArr[i]] > fre[indexedArr[j]]
		}
		// 如果 score 和 fre 都相同，按照 length 排序，length 值大的排在前面
		return length[indexedArr[i]] > length[indexedArr[j]]
	})

	// 对索引进行编号
	for i, idx := range indexedArr {
		ordArr[idx] = i
	}

	return ordArr
}
