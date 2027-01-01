package benchmark

import (
	"fmt"
	"github.com/goccy/go-json"
)

type Indicator struct {
	MethodName string // 方法名称

	// Need Computed Items
	SpaSaving float64 // 压缩后节约空间百分比
	Time      float64 // 压缩 + 传输 + 解压缩 单位 秒
	Ratio     float64 // 源数据大小与压缩后数据大小的比值，这个值越大表示压缩的效果越好
	AvgTPS    float64 // 平均吞吐量，算法最重要的性能指标，它是压缩+传输+解压缩的单位时间内的平均速率
	TRR       float64 // 它是AvgTPS与Ratio的比值，若吞吐量与压缩比都较好的情况下，对物联网—云端应用则更侧重AvgTPS参数，它的值可代表对平台中资源的消耗程度

	// Need Feed Items
	CompressTimeSumNs         int64 // 压缩时间总和纳秒
	DecompressTimeSumNs       int64 // 解压时间总和纳秒
	TransportTimeSumNs        int64 // 传输时间总和纳秒
	BeforeCompressDataByteSum int64 // 压缩前的数据字节总和
	AfterCompressDataByteSum  int64 // 压缩后的数据字节总和
	ClientPostDataByteSum     int64 // 客户端提交数据字节总和
	ClientPostRowDataByteSum  int64 // 客户端提交未压缩字节总和
	InteractionTimes          int   // 提交次数计次

	// Need Computed Items
	CompressTimeSumS           float64 // 压缩时间总和秒
	DecompressTimeSumS         float64 // 解压时间总和秒
	TransportTimeSumS          float64 // 传输时间总和秒
	BeforeCompressDataMByteSum float64 // 压缩前的数据MB字节总和
	AfterCompressDataMByteSum  float64 // 压缩后的数据MB字节总和
	ClientPostDataMByteSum     float64 // 客户端提交数据MB字节总和
	ClientPostRowDataMByteSum  float64 // 客户端提交未压缩数据字节总和
}

func NewIndicator(methodName string) *Indicator {
	return &Indicator{
		MethodName: methodName,
	}
}

func (r *Indicator) Feed(CompressTimeNs, DecompressTimeNs, TransportTimeNs,
	BeforeCompressDataByte, AfterCompressDataByte, ClientPostDataByte, ClientPostRowDataByte int64) {
	r.InteractionTimes++
	r.CompressTimeSumNs += CompressTimeNs
	r.DecompressTimeSumNs += DecompressTimeNs
	r.TransportTimeSumNs += TransportTimeNs
	r.BeforeCompressDataByteSum += BeforeCompressDataByte
	r.AfterCompressDataByteSum += AfterCompressDataByte
	r.ClientPostDataByteSum += ClientPostDataByte       // 客户端提交压缩
	r.ClientPostRowDataByteSum += ClientPostRowDataByte // 客户端提交未压缩
}

func (r *Indicator) Calculate() {
	r.CompressTimeSumS = float64(r.CompressTimeSumNs) / 1_000_000_000
	r.DecompressTimeSumS = float64(r.DecompressTimeSumNs) / 1_000_000_000
	r.TransportTimeSumS = float64(r.TransportTimeSumNs) / 1_000_000_000

	r.BeforeCompressDataMByteSum = float64(r.BeforeCompressDataByteSum) / (1024 * 1024)
	r.AfterCompressDataMByteSum = float64(r.AfterCompressDataByteSum) / (1024 * 1024)
	r.ClientPostDataMByteSum = float64(r.ClientPostDataByteSum) / (1024 * 1024)
	r.ClientPostRowDataMByteSum = float64(r.ClientPostRowDataByteSum) / (1024 * 1024)

	r.SpaSaving = (r.ClientPostRowDataMByteSum - r.AfterCompressDataMByteSum) / r.ClientPostRowDataMByteSum * 100
	r.Time = r.CompressTimeSumS + r.DecompressTimeSumS + r.TransportTimeSumS
	r.Ratio = r.ClientPostRowDataMByteSum / r.AfterCompressDataMByteSum
	r.AvgTPS = r.ClientPostRowDataMByteSum / r.Time
	r.TRR = r.AvgTPS / r.Ratio
}

// ToJSON 将对象转换为 JSON 字符串
func (r *Indicator) ToJSON() (string, error) {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ToString 返回对象的字符串表示
func (r *Indicator) String() string {
	return fmt.Sprintf("Method: %s, SpaSaving: %.2f%%, Time: %.2fs, Ratio: %.2f, AvgTPS: %.2f MB/s, TRR: %.2f",
		r.MethodName, r.SpaSaving, r.Time, r.Ratio, r.AvgTPS, r.TRR)
}
