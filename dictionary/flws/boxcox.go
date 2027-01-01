package flws

import (
	"errors"
	"fmt"
	"gonum.org/v1/gonum/optimize"
	"gonum.org/v1/gonum/stat"
	"math"
)

/**
- boxCox 变换在处理极差较大的数据时有很好的表现，能够抑制极值到一定返回，后经过Z-Score变换能够进一步将数据进行正则化
- 在BoxCox有两个参数，一个是数据，另一个是lambda，不同的lambda对于变换有不同的影响，这里使用优化器对求解lambda的极大似然函数进行求最优化值
- 最终求解出lambda
- 需要回答的问题有：
- 1. lambda 的作用是什么？ 什么样的 lambda 是最优值？ 其能够让变换后的数据呈现什么样的效果？
*/

// boxCoxDefinition box-cox变换定义 默认输入m全部大于0
// 函数定义:
//
//		\begin{array}{c} t_i(\lambda) = \begin{cases}
//		\frac{x_i^\lambda - 1}{\lambda}, & \lambda \neq 0 \\
//		\ln(x_i), & \lambda = 0
//		\end{cases} \end{array}
//	  boxCox对于元素没有起伏的样本无法变换, 且元素需要大于0
func boxCoxDefinition(m []int64, lambda float64) []float64 {
	res := make([]float64, len(m))

	for i, x := range m {
		if lambda == 0 {
			res[i] = math.Log(float64(x))
		} else {
			res[i] = (math.Pow(float64(x), lambda) - 1) / lambda
		}
	}

	return res
}

// logLikelihood 定义极大似然函数
// 函数定义:
//
//	\mathcal{L}(\lambda) = -\frac{n}{2} \ln\left( \sigma_T^2(\lambda) \right) + (\lambda - 1) \sum_{i=1}^{n} \ln(x_i)
func logLikelihood(m []int64, lambda float64) float64 {
	n := float64(len(m))
	b := boxCoxDefinition(m, lambda)  // 进行BoxCox转换
	variance := stat.Variance(b, nil) // 方差

	lnSum := 0.0
	for i := 0; i < len(m); i++ {
		lnSum += math.Log(float64(m[i]))
	}

	return (lambda-1.0)*lnSum - (n/2)*math.Log10(variance)
}

// 定义一个优化器 定义一个优化函数 进行找一个最大
// 这个优化器从
// 使用gonum的优化算法进行lambda优化
func optimizeLambda(m []int64) (float64, error) {
	// 定义优化函数，这里我们通过传入 lambda 的不同值来计算对数似然
	targetFunc := func(lambda []float64) float64 {
		// 返回对数似然的负值，最小化该负值即等于最大化原始对数似然
		return (-1) * logLikelihood(m, lambda[0])
	}

	// 定义优化问题
	problem := optimize.Problem{
		Func: targetFunc,
	}

	// 初始化：我们尝试使用多个不同的初始点来增强稳定性
	initXValues := [][]float64{
		{0},    // 初始点 0
		{0.5},  // 初始点 0.5
		{-0.5}, // 初始点 -0.5
		{1},    // 初始点 1
	}

	var bestResult *optimize.Result
	var bestError error

	// 迭代多次不同的初始值
	for _, initX := range initXValues {
		// 使用优化器进行优化
		result, err := optimize.Minimize(problem, initX, nil, &optimize.NelderMead{})
		if err != nil {
			fmt.Println("Error during optimization:", err)
			continue
		}

		// 如果结果是有效的并且比之前的结果更好，更新最佳结果
		if bestResult == nil || result.F < bestResult.F {
			bestResult = result
			bestError = err
		}
	}

	// 如果优化失败，返回错误
	if bestResult == nil {
		return 0, fmt.Errorf("optimization failed: %v", bestError)
	}

	// 打印结果
	//fmt.Printf("Optimization finished with status: %v\n", bestResult.Status)

	// 返回最优的lambda值
	return bestResult.X[0], nil
}

// OptimizedBoxCoxTransfer 最优化参数的Box-Cox变换
func OptimizedBoxCoxTransfer(m []int64) ([]float64, error) {
	if len(m) == 0 {
		return nil, errors.New("input data is empty")
	}

	isAllSame := true
	for _, v := range m {
		if v < 0 {
			return nil, errors.New("BoxCox 不能处理负数")
		}
		if v != m[0] {
			isAllSame = false
		}
	}

	if isAllSame { // 如果所有元素相同 直接返回 m 的 []float 版本
		float64Slice := make([]float64, len(m)) // 创建一个相同长度的 []float64
		for i, v := range m {
			float64Slice[i] = float64(v) // 显式类型转换
		}
		return float64Slice, nil
	}

	lambda, err := optimizeLambda(m)
	if err != nil {
		return nil, err
	}

	//fmt.Println("lambda:", lambda)
	result := boxCoxDefinition(m, lambda)
	//fmt.Println("result", result)

	return result, nil
}
