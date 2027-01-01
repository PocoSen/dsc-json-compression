package fastlz

import (
	"errors"
	"github.com/fananchong/fastlz-go"
)

// Decompress 函数接收压缩的字节数据并返回解压缩后的字节切片和错误信息
// Decompress 函数接收压缩的字节数据并返回解压缩后的字节切片和错误信息
func Decompress(compressedData []byte) ([]byte, error) {
	buffer := make([]byte, 1024)
	if len(compressedData) > 1024 {
		buffer = make([]byte, len(compressedData)+len(compressedData)/2)
	}

	decompressLen := fastlz.Fastlz_decompress(compressedData, len(compressedData), buffer, len(buffer))
	if decompressLen == 0 {
		if len(compressedData) < 16 {
			return compressedData, nil
		}
		print("fastlz decompress 0 length, data = %0X\n", compressedData)
	}

	return buffer[:decompressLen], nil
}

// Compress 函数接收原始字节数据并返回压缩后的字节切片和错误信息
func Compress(data []byte) ([]byte, error) {
	// 如果输入数据小于 16 字节，直接返回原数据
	if len(data) < 16 {
		return data, nil
	}

	// 输出缓冲区必须至少比输入缓冲区大 5%，且最小 66 字节
	outputBufferSize := len(data) + len(data)/20 // 大约 5% 的增量
	if outputBufferSize < 66 {
		outputBufferSize = 66
	}

	// 创建压缩后的输出缓冲区
	compressedData := make([]byte, outputBufferSize)

	// 使用 fastlz 进行压缩
	compressedLen := fastlz.Fastlz_compress(data, len(data), compressedData)
	if compressedLen == 0 {
		return nil, errors.New("fastlz compress failed")
	}

	// 返回压缩后的数据
	return compressedData[:compressedLen], nil
}
