package miniz

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
)

// Decompress 函数接收压缩的字节数据并返回解压缩后的字节数据和错误信息
func Decompress(compressedData []byte) ([]byte, error) {
	// 创建一个字节缓冲区
	reader := bytes.NewReader(compressedData)

	// 创建 zlib 解压缩器
	zlibReader, err := zlib.NewReader(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to create zlib reader: %v", err)
	}
	defer zlibReader.Close()

	// 读取解压缩后的字节数据
	uncompressedData, err := io.ReadAll(zlibReader) // 替代过时的 ioutil.ReadAll
	if err != nil {
		return nil, fmt.Errorf("failed to read uncompressed data: %v", err)
	}

	// 返回解压缩后的字节数据和 nil 错误
	return uncompressedData, nil
}

// Compress 函数接收原始字节数据并返回压缩后的字节数据和错误信息
func Compress(data []byte) ([]byte, error) {
	// 创建一个字节缓冲区，用于存储压缩数据
	var buffer bytes.Buffer

	// 创建 zlib 压缩器
	writer := zlib.NewWriter(&buffer)

	// 将数据写入压缩器
	_, err := writer.Write(data)
	if err != nil {
		writer.Close() // 确保资源关闭
		return nil, fmt.Errorf("failed to write data to zlib writer: %v", err)
	}

	// 关闭压缩器以完成压缩过程
	err = writer.Close()
	if err != nil {
		return nil, fmt.Errorf("failed to close zlib writer: %v", err)
	}

	// 返回压缩后的字节数据和 nil 错误
	return buffer.Bytes(), nil
}
