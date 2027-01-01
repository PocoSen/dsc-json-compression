package lz4

import (
	"bytes"
	"github.com/pierrec/lz4/v4"
	"io"
)

// Decompress takes LZ4-compressed data as input and returns the decompressed data.
// It returns an error if decompression fails.
func Decompress(compressedData []byte) ([]byte, error) {
	// 创建一个 bytes.Reader 作为输入源
	reader := bytes.NewReader(compressedData)

	// 创建一个 LZ4 Reader
	lz4Reader := lz4.NewReader(reader)

	// 使用 ioutil.ReadAll 读取解压后的数据
	decompressedData, err := io.ReadAll(lz4Reader)
	if err != nil {
		return nil, err
	}

	return decompressedData, nil
}

// DecompressHC decompresses LZ4 compressed data in raw block format.
func DecompressHC(compressedData []byte) ([]byte, error) {
	// Initial guess for the decompressed data buffer size
	var decompressedData []byte
	estimatedSize := len(compressedData) * 4 // Start with a guess

	for {
		// Allocate a buffer for the decompressed data
		decompressedData = make([]byte, estimatedSize)

		n, err := lz4.UncompressBlock(compressedData, decompressedData)
		if err != nil {
			// Check if the error is due to buffer size
			if err.Error() == "invalid source or destination buffer too short" {
				// Increase the buffer size and retry
				estimatedSize *= 2
				continue
			}
			return nil, err
		}

		// Successful decompression
		return decompressedData[:n], nil
	}
}

// Compress compresses data using the LZ4 algorithm.
// It returns the compressed data or an error if compression fails.
func Compress(data []byte) ([]byte, error) {
	// 创建一个字节缓冲区用于存放压缩后的数据
	var buffer bytes.Buffer

	// 创建一个 LZ4 Writer
	writer := lz4.NewWriter(&buffer)

	// 写入未压缩数据到 LZ4 Writer
	_, err := writer.Write(data)
	if err != nil {
		return nil, err
	}

	// 关闭 Writer 以确保所有数据被正确刷新到缓冲区
	err = writer.Close()
	if err != nil {
		return nil, err
	}

	// 返回压缩后的数据
	return buffer.Bytes(), nil
}

// CompressHC compresses data using the LZ4HC (high compression) algorithm.
// It returns the compressed data or an error if compression fails.
func CompressHC(data []byte) ([]byte, error) {
	// 计算压缩后数据的最大可能大小
	estimatedSize := lz4.CompressBlockBound(len(data))
	compressedData := make([]byte, estimatedSize)

	// 创建一个高压缩率的压缩器
	compressor := lz4.CompressorHC{
		Level: lz4.Level9, // 设置为最高压缩级别
	}

	// 调用 CompressBlock 方法进行压缩
	n, err := compressor.CompressBlock(data, compressedData)
	if err != nil {
		return nil, err
	}

	// 返回实际压缩的数据
	return compressedData[:n], nil
}
