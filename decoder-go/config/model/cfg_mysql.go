package model

type MysqlCfg struct {
	Path         string `yaml:"path"`
	Port         string `yaml:"port"`
	Config       string `yaml:"config"`
	DbName       string `yaml:"db-name"`
	Username     string `yaml:"username"`
	Password     string `yaml:"password"`
	MaxIdleConns int    `yaml:"max-idle-conns"`
	MaxOpenConns int    `yaml:"max-open-conns"`
	LogZap       bool   `yaml:"log-zap"`
}
