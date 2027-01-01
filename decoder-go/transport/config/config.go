package config

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
)

func LoadConfig(path string) (*ClientConfigs, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	var config ClientConfigs
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析YAML失败: %v", err)
	}

	return &config, nil
}

func LoadConfigRelativePath(relativePath string) (*ClientConfigs, error) {
	// 获取当前工作目录
	currentDir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("获取当前工作目录失败: %v", err)
	}

	// 拼接绝对路径
	absolutePath := filepath.Join(currentDir, relativePath)

	// 调用原有 LoadConfig 函数
	return LoadConfig(absolutePath)
}
