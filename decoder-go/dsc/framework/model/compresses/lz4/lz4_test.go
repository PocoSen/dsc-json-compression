package lz4

import (
	"bytes"
	"log"
	"testing"
	"time"
)

// TestCompressDecompress 测试 Compress 和 Decompress 的正确性
func TestCompressDecompress(t *testing.T) {
	// 测试用例数据：原始数据
	originalData := []byte("111111111111111111111232222111111111111111111111111111111111111111")

	// 记录原始数据的大小
	originalSize := len(originalData)

	// 压缩数据并记录时间
	startCompress := time.Now()
	compressedData, err := Compress(originalData)
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}
	compressDuration := time.Since(startCompress)

	// 解压数据并记录时间
	startDecompress := time.Now()
	decompressedData, err := Decompress(compressedData)
	if err != nil {
		t.Fatalf("Decompress failed: %v", err)
	}
	decompressDuration := time.Since(startDecompress)

	// 计算压缩率
	compressedSize := len(compressedData)
	compressionRatio := float64(originalSize) / float64(compressedSize)

	// 输出信息
	log.Printf("Original size: %d bytes", originalSize)
	log.Printf("Compressed size: %d bytes", compressedSize)
	log.Printf("Compression ratio: %.2f%%", compressionRatio*100)
	log.Printf("Compression time: %v", compressDuration)
	log.Printf("Decompression time: %v", decompressDuration)

	// 比较解压后的数据是否与原始数据一致
	if !bytes.Equal(originalData, decompressedData) {
		t.Fatalf("Decompress failed: original and decompressed data do not match")
	} else {
		t.Logf("Decompress passed: %v", decompressedData)
	}
}

func TestCompressHCDecompressHC(t *testing.T) {
	// 测试用例数据：原始数据
	originalData := []byte("111111111111111111111232222111111111111111111111111111111111111111")

	// 记录原始数据的大小
	originalSize := len(originalData)

	// 压缩数据并记录时间
	startCompress := time.Now()
	compressedData, err := CompressHC(originalData)
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}
	compressDuration := time.Since(startCompress)

	// 解压数据并记录时间
	startDecompress := time.Now()
	decompressedData, err := DecompressHC(compressedData)
	if err != nil {
		t.Fatalf("Decompress failed: %v", err)
	}
	decompressDuration := time.Since(startDecompress)

	// 计算压缩率
	compressedSize := len(compressedData)
	compressionRatio := float64(originalSize) / float64(compressedSize)

	// 输出信息
	log.Printf("Original size: %d bytes", originalSize)
	log.Printf("Compressed size: %d bytes", compressedSize)
	log.Printf("Compression ratio: %.2f%%", compressionRatio*100)
	log.Printf("Compression time: %v", compressDuration)
	log.Printf("Decompression time: %v", decompressDuration)

	// 比较解压后的数据是否与原始数据一致
	if !bytes.Equal(originalData, decompressedData) {
		t.Fatalf("Decompress failed: original and decompressed data do not match")
	} else {
		t.Logf("Decompress passed: %v", decompressedData)
	}
}
