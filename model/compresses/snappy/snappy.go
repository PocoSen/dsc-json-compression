package snappy

import (
	"github.com/golang/snappy"
)

// Decompress 函数接收压缩的字节数据，返回解压缩后的字节数据和错误信息
func Decompress(compressedData []byte) ([]byte, error) {
	// 使用 Snappy 解压缩数据
	decompressedData, err := snappy.Decode(nil, compressedData)
	if err != nil {
		return nil, err // 返回错误信息
	}
	return decompressedData, nil // 返回解压缩后的数据
}

func Compress(data []byte) ([]byte, error) {
	// 使用 Snappy 压缩数据
	compressedData := snappy.Encode(nil, data)
	return compressedData, nil // 返回压缩后的数据
}
