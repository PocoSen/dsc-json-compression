package zstand

import (
	"fmt"
	"github.com/klauspost/compress/zstd"
)

// Compress 压缩函数
func Compress(jsonStr string, dict []byte) ([]byte, error) {
	encoder, err := zstd.NewWriter(nil, zstd.WithEncoderDict(dict))
	if err != nil {
		return nil, fmt.Errorf("创建压缩器失败: %v", err)
	}
	defer encoder.Close()

	compressedData := encoder.EncodeAll([]byte(jsonStr), nil)

	return compressedData, nil
}

// Decompress 解压函数
func Decompress(compressedData []byte, dict []byte) ([]byte, error) {
	decoder, err := zstd.NewReader(nil, zstd.WithDecoderDicts(dict))
	if err != nil {
		return nil, fmt.Errorf("创建解压器失败: %v", err)
	}
	defer decoder.Close()

	decompressedData, err := decoder.DecodeAll(compressedData, nil)

	if err != nil {
		return nil, fmt.Errorf("解压失败: %v", err)
	}
	return decompressedData, nil
}
