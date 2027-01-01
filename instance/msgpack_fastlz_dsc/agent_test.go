package msgpack_fastlz_dsc

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

func TestSampleUse(t *testing.T) {
	data := `{"arr":["c",2,"c",null],"bang":"闪光弹","obj":{"next_ott":"不如跳舞"},"otto":"我爱你亲爱的祖国","singleArr":[2]}`
	dict := map[string]int{
		"otto":     1,
		"next_ott": 2,
		"c":        10086,
	}

	compressedData, _ := Compress(data, dict)
	uncompressedData, _ := Decompress(compressedData, dict)

	t.Logf("orginData:%v\n", data)
	t.Logf("decompres:%v\n", uncompressedData)

}

func TestCompressionDecompressAllSubstitution(t *testing.T) {
	data := `{"arr":["c",2,"c",null],"bang":"闪光弹","obj":{"next_ott":"不如跳舞"},"otto":"我爱你亲爱的祖国","1":[2]}`

	dict := map[string]int{
		"otto":     1,
		"next_ott": 2,
		"c":        10086,
		"arr":      3,
		"bang":     4,
		"obj":      5,
	}

	// 测试正确性
	t.Run("Correctness", func(t *testing.T) {
		compressed, err := Compress(data, dict)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("Compressed size: %d bytes", len(compressed))

		decompressed, err := Decompress(compressed, dict)
		if err != nil {
			t.Fatal(err)
		}

		// 比较 JSON 字符串，忽略顺序
		var originalObj, decompressedObj interface{}
		if err := json.Unmarshal([]byte(data), &originalObj); err != nil {
			t.Fatal("Failed to unmarshal original data:", err)
		}
		if err := json.Unmarshal([]byte(decompressed), &decompressedObj); err != nil {
			t.Fatal("Failed to unmarshal decompressed data:", err)
		}

		// 递归比较两者是否相同
		if !compareJSON(originalObj, decompressedObj) {
			t.Fatalf("Decompressed data does not match original data, \nO:%v, \nD:%v", originalObj, decompressedObj)
		} else {
			t.Logf("Correctness Pass")
		}
	})

	// 测试压缩比
	t.Run("CompressionRatio", func(t *testing.T) {
		originalSize := len(data)
		compressed, err := Compress(data, dict)
		if err != nil {
			t.Fatal(err)
		}
		compressedSize := len(compressed)
		compressionRatio := float64(compressedSize) / float64(originalSize)

		t.Logf("Original size: %d bytes", originalSize)
		t.Logf("Compressed size: %d bytes", compressedSize)
		t.Logf("Compression ratio: %.2f", compressionRatio)

		// 可以设置一个压缩比阈值，根据实际情况调整
		if compressionRatio > 1.0 {
			t.Fatalf("Compression ratio is worse than expected: %.2f", compressionRatio)
		}
	})

	// 测试压缩时间
	t.Run("CompressionTime", func(t *testing.T) {
		start := time.Now()
		_, err := Compress(data, dict)
		if err != nil {
			t.Fatal(err)
		}
		duration := time.Since(start)
		t.Logf("Compression time: %s", duration)
		// 可以设置一个期望的最大时间，根据实际的压缩算法来定
		if duration > 500*time.Millisecond {
			t.Fatalf("Compression took too long: %s", duration)
		}
	})

	// 测试解压时间
	t.Run("DecompressionTime", func(t *testing.T) {
		compressed, err := Compress(data, dict)
		if err != nil {
			t.Fatal(err)
		}

		start := time.Now()
		_, err = Decompress(compressed, dict)
		if err != nil {
			t.Fatal(err)
		}
		duration := time.Since(start)
		t.Logf("Decompression time: %s", duration)
		// 可以设置一个期望的最大时间
		if duration > 500*time.Millisecond {
			t.Fatalf("Decompression took too long: %s", duration)
		}
	})
}

// JSON 比较的辅助函数，忽略顺序
func compareJSON(a, b interface{}) bool {
	// 使用 JSON 序列化比较两个对象
	aBytes, _ := json.Marshal(a)
	bBytes, _ := json.Marshal(b)
	return bytes.Equal(aBytes, bBytes)
}
