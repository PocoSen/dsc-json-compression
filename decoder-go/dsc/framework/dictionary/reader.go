package dictionary

import (
	"fmt"
	"github.com/goccy/go-json"
	"os"
)

func openDatasetFile(jsonDatasetFilePath string) ([]map[string]interface{}, error) {
	dataset := make([]map[string]interface{}, 0)

	// 打开文件
	file, err := os.Open(jsonDatasetFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %v", err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			fmt.Printf("failed to close file: %v", err)
		}
	}(file)

	// 使用 json.NewDecoder 按行解码 JSON
	decoder := json.NewDecoder(file)

	for {
		var obj map[string]interface{}
		if err := decoder.Decode(&obj); err != nil {
			if err.Error() == "EOF" {
				break // 文件结束
			}
			return nil, fmt.Errorf("failed to unmarshal JSON: %v", err)
		}
		dataset = append(dataset, obj)
	}

	return dataset, nil
}

func openDatasetFileStr(jsonDatasetFilePath string) ([]string, error) {
	m, err := openDatasetFile(jsonDatasetFilePath)
	if err != nil {
		return nil, err
	}

	dataset := make([]string, 0)

	for _, line := range m {
		b, err := json.Marshal(line)
		if err != nil {
			return nil, err
		}
		dataset = append(dataset, string(b))
	}

	return dataset, nil
}

func GetDictionaryWithFile(datasetPath string, flwsWeight float64) (map[string]int, error) {
	dataset, err := openDatasetFile(datasetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open dataset: %v", err)
	}

	return GetDictionary(dataset, flwsWeight)
}

func TrainWithFile(datasetPath string, en CompressMethod, de DecompressMethod) (map[string]int, error) {
	dataset, err := openDatasetFile(datasetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open dataset: %v", err)
	}

	return Train(dataset, en, de)
}
