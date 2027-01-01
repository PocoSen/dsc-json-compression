package model

import (
	"DSC_Middleware_Core/dsc/framework/model/utils"
	"errors"
	"log"
)
import "github.com/goccy/go-json"

type DictSubstitutionMethod interface {
	Encode(data map[string]interface{}, dict map[string]int) map[interface{}]interface{} // Key: 将String替换为Int
	Decode(data map[interface{}]interface{}, dict map[string]int) map[string]interface{} // Key: 将Int替换为String
}

type SerializationMethod interface {
	Encode(data map[interface{}]interface{}) ([]byte, error) // 进行序列化编码
	Decode(data []byte) (map[interface{}]interface{}, error) // 进行序列化解码
}

type CompressionMethod interface {
	Compress(data []byte) ([]byte, error)   // 进行压缩
	Decompress(data []byte) ([]byte, error) // 进行解压
}

type DSCModel struct {
	DictSubstitution DictSubstitutionMethod
	Serialization    SerializationMethod
	Compression      CompressionMethod
}

func NewDSCMethod(D DictSubstitutionMethod, S SerializationMethod, C CompressionMethod) *DSCModel {
	return &DSCModel{
		DictSubstitution: D,
		Serialization:    S,
		Compression:      C,
	}
}

// Compress 压缩
func (r *DSCModel) Compress(jsonStr string, dict map[string]int) ([]byte, error) {
	// 将JSON字符串转化为JSON对象
	var data map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &data)
	if err != nil {
		log.Fatalf("Error unmarshalling JSON: %v", err)
		return nil, err
	}

	// 进行字典编码
	replaced := r.DictSubstitution.Encode(data, dict)
	if replaced == nil {
		return nil, errors.New("error DictSubstitution Encode")
	}

	// 进行序列化编码
	serialized, err := r.Serialization.Encode(replaced)
	if err != nil {
		log.Fatalf("Error serializing: %v", err)
		return nil, err
	}

	// 数据内容压缩
	compressedData, err := r.Compression.Compress(serialized)
	if err != nil {
		log.Fatalf("Error compressing: %v", err)
		return nil, err
	}

	// 返回压缩后的内容
	return compressedData, nil
}

// Decompress 解压缩
func (r *DSCModel) Decompress(CompressedData []byte, dict map[string]int) (string, error) {
	// 数据内容解压缩
	serialized, err := r.Compression.Decompress(CompressedData)
	if err != nil {
		log.Fatalf("Error decompressing: %v", err)
		return "", err
	}

	// 进行序列化解码
	replaced, err := r.Serialization.Decode(serialized)
	if err != nil {
		log.Fatalf("Error unserializing: %v, data = %0X\n", err, serialized)
		return "", err
	}

	// 进行字典解码
	data := r.DictSubstitution.Decode(replaced, dict)
	if data == nil {
		return "", errors.New("error DictSubstitution Decode")
	}

	// 将JSON对象转化为JSON字符串
	jsonStr, err := utils.ConvertToJSONStr(data)
	if err != nil {
		log.Fatalf("Error marshalling JSON: %v", err)
	}

	// 返回解压缩后内容
	return jsonStr, nil
}

// DynamicDecompressHeader 动态解压缩前置处理
// 对CompressedData进行解压缩、CBOR解码，最终返回解码后的Map内存对象 map[interface{}]interface{}
// 前置处理实际上对压缩数据进行字典替换操作前的解压与解码工作，并将最终的解码对象进行输出，用来查询所需要解码的编码字典
func (r *DSCModel) DynamicDecompressHeader(CompressedData []byte) (map[interface{}]interface{}, error) {
	// 数据内容解压缩
	serialized, err := r.Compression.Decompress(CompressedData)
	if err != nil {
		log.Fatalf("Error decompressing: %v", err)
		return nil, err
	}

	// 进行序列化解码
	replaced, err := r.Serialization.Decode(serialized)
	if err != nil {
		log.Fatalf("Error unserializing: %v, data = %0X\n", err, serialized)
		return nil, err
	}

	// 返回解压缩后内容
	return replaced, nil
}

// DynamicDecompressTail 动态解压缩收尾处理
// 动态解压缩收尾处理接收字典副本对数据进行解码
// DynamicDecompressHeader与DynamicDecompressTail能够组合成为完整的Decompress步骤
func (r *DSCModel) DynamicDecompressTail(replaced map[interface{}]interface{}, dict map[string]int) (string, error) {
	// 进行字典解码
	data := r.DictSubstitution.Decode(replaced, dict)
	if data == nil {
		return "", errors.New("error DictSubstitution Decode")
	}

	// 将JSON对象转化为JSON字符串
	jsonStr, err := utils.ConvertToJSONStr(data)
	if err != nil {
		log.Fatalf("Error marshalling JSON: %v", err)
	}

	// 返回解压缩后内容
	return jsonStr, nil
}
