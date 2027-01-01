package dictionary

import (
	"DSC_Middleware_Core/dsc/framework/dictionary/flws"
	"fmt"
	"github.com/MaxHalford/eaopt"
	"github.com/goccy/go-json"
	"math/rand"
	"reflect"
)

// Context 包含需要传递的参数
type Context struct {
	Dataset []map[string]interface{}
	En      CompressMethod
	De      DecompressMethod
}

// Vector 表示基因个体，每个个体都有一个 flwsWeight 值和指向上下文的引用
type Vector struct {
	Genotype []float64 // 基因（flwsWeight 值）
	Context  *Context  // 指向上下文对象的引用
}

type CompressMethod func(jsonStr string, dict map[string]int) ([]byte, error)
type DecompressMethod func(CompressedData []byte, dict map[string]int) (string, error)

// Evaluate 实现适应度评估方法
func (X Vector) Evaluate() (float64, error) {
	// 使用 flwsWeight 和上下文参数进行评估
	flwsWeight := X.Genotype[0] // 假设 Vector 只包含一个值
	return -optimizeFunction(flwsWeight, X.Context.Dataset, X.Context.En, X.Context.De), nil
}

// Mutate 实现变异操作
func (X Vector) Mutate(rng *rand.Rand) {
	// 均匀变异：以一定概率随机生成新的值
	if rng.Float64() < 0.8 { // 80% 概率变异
		X.Genotype[0] = rng.Float64() // 生成 [0,1] 范围内的随机值
	}
}

// Crossover 实现加权平均交叉操作（单值优化）
func (X Vector) Crossover(Y eaopt.Genome, rng *rand.Rand) {
	// 类型断言是 Vector 类型
	if other, ok := Y.(Vector); ok {
		// 生成随机权重 alpha
		alpha := rng.Float64() // 生成 [0,1] 范围内的随机权重

		// 父代的值
		w1 := X.Genotype[0]
		w2 := other.Genotype[0]

		// 使用加权平均交叉生成子代
		X.Genotype[0] = alpha*w1 + (1-alpha)*w2
		other.Genotype[0] = (1-alpha)*w1 + alpha*w2
	} else {
		panic("Type assertion failed: Y is not of type Vector")
	}
}

// Clone 实现克隆操作
func (X Vector) Clone() eaopt.Genome {
	// 克隆基因个体
	cloned := Vector{
		Genotype: make([]float64, len(X.Genotype)),
		Context:  X.Context, // 上下文指针可以直接共享
	}
	copy(cloned.Genotype, X.Genotype)
	return cloned
}

// VectorFactory 生成一个随机的 Vector
func VectorFactory(ctx *Context) func(rng *rand.Rand) eaopt.Genome {
	return func(rng *rand.Rand) eaopt.Genome {
		// 创建一个随机的 Vector，并将上下文传递给它
		return Vector{
			Genotype: []float64{rng.Float64()}, // 生成 [0,1] 范围内的随机值
			Context:  ctx,                      // 传递上下文引用
		}
	}
}

// optimizeSolve 函数：优化处理主逻辑
// 对optimizeFunction进行最优化求解
//
//	例如：y = f(x)，max y = f(x') ，返回 x' 和 max y
func optimizeSolve(dataset []map[string]interface{}, en CompressMethod, de DecompressMethod) (float64, float64) {
	// 初始化上下文
	ctx := &Context{
		Dataset: dataset,
		En:      en,
		De:      de,
	}

	// 创建遗传算法实例
	var ga, err = eaopt.NewDefaultGAConfig().NewGA()
	if err != nil {
		panic(err)
	}

	// 配置遗传算法
	ga.NGenerations = 3    // 运行 20 代
	ga.PopSize = 5         // 种群大小设为 50
	ga.ParallelEval = true // 关闭并行评估（方便调试）

	// 添加回调函数以跟踪进度
	ga.Callback = func(ga *eaopt.GA) {
		fmt.Printf("Generation %d: Best fitness = %f\n", ga.Generations, -ga.HallOfFame[0].Fitness)
	}

	// 寻找最小值（而不是最大值）
	err = ga.Minimize(VectorFactory(ctx)) // 传入上下文
	if err != nil {
		panic(err)
	}

	// 获取最优解
	bestGenome := ga.HallOfFame[0].Genome.(Vector) // 最优基因
	bestFitness := -ga.HallOfFame[0].Fitness       // 最优适应度值
	bestWeight := bestGenome.Genotype[0]           // 获取最优权重

	fmt.Println("bestWeight", bestWeight, "bestFitness", bestFitness)

	// 重点测试FLWS=1
	uniBestWeight := 1.0
	uniBestFitness := optimizeFunction(uniBestWeight, dataset, en, de)
	if uniBestFitness > bestFitness {
		fmt.Println("uniBestWeight", uniBestWeight, "uniBestFitness", uniBestFitness)
		return uniBestWeight, uniBestFitness
	}

	return bestWeight, bestFitness
}

// 最优化目标 - 整体压缩率最大 y = f(x)，寻找 max y 下的 x'
func optimizeFunction(flwsWeight float64, dataset []map[string]interface{}, en CompressMethod, de DecompressMethod) float64 {
	// 构建在 flwsWeight 下的字典
	countTable := CountKeyFrequent(dataset)
	dictionary, err := flws.ExportDict(countTable, flwsWeight)
	if err != nil {
		panic("optimizeFunction failed" + err.Error())
	}

	originSize := 0
	encodedSize := 0
	for _, o := range dataset {
		// 将 o 转化为 b
		b, err := json.Marshal(o)
		if err != nil {
			panic("optimizeFunction failed" + err.Error())
		}
		originSize += len(b)

		// 压缩 b 到 e
		e, err := en(string(b), dictionary)
		if err != nil {
			panic("optimizeFunction failed" + err.Error())
		}
		encodedSize += len(e)

		// 解压 e 到 r
		s, err := de(e, dictionary)
		if err != nil {
			panic("optimizeFunction failed" + err.Error())
		}

		// 若 压缩前的b 与 解压缩后的s 不一致 则说明压缩有问题
		if IsJSONEqual(s, string(b)) == false {
			panic("optimizeFunction failed: compress and decompress not match")
		}
	}

	// 返回压缩率
	return float64(originSize-encodedSize) / float64(originSize)
}

// IsJSONEqual 判断两个 JSON 字符串是否一致
func IsJSONEqual(jsonStr1, jsonStr2 string) bool {
	var obj1, obj2 interface{}

	// 将第一个 JSON 字符串解析为通用对象
	err := json.Unmarshal([]byte(jsonStr1), &obj1)
	if err != nil {
		return false
	}

	// 将第二个 JSON 字符串解析为通用对象
	err = json.Unmarshal([]byte(jsonStr2), &obj2)
	if err != nil {
		return false
	}

	// 使用 reflect.DeepEqual 比较两个对象是否相等
	return reflect.DeepEqual(obj1, obj2)
}
