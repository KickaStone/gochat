package config

import (
	"fmt"
	"os"
	"time"

	"github.com/BurntSushi/toml"
)

type MainConfig struct {
	AppName  string `toml:"appName"`
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	CertFile string `toml:"certFile"`
	KeyFile  string `toml:"keyFile"`
}

type MysqlConfig struct {
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	User     string `toml:"user"`
	Password string `toml:"password"`
	Database string `toml:"database"`
}

type RedisConfig struct {
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Password string `toml:"password"`
	Db       int    `toml:"db"`
}

type AutoCodeConfig struct {
	AccessKeyID     string `toml:"accessKeyID"`
	AccessKeySecret string `toml:"accessKeySecret"`
	SignName        string `toml:"signName"`
	TemplateCode    string `toml:"templateCode"`
}

type LogConfig struct {
	LogPath      string `toml:"logPath"`
	FileLevel    string `toml:"fileLevel" default:"debug"`
	ConsoleLevel string `toml:"consoleLevel" default:"debug"`
}

type KafkaConfig struct {
	MessageMode string        `toml:"messageMode"`
	HostPort    string        `toml:"hostPort"`
	LoginTopic  string        `toml:"loginTopic"`
	LogoutTopic string        `toml:"logoutTopic"`
	ChatTopic   string        `toml:"chatTopic"`
	Partition   int           `toml:"partition"`
	Timeout     time.Duration `toml:"timeout"`
}

type StaticSrcConfig struct {
	StaticAvatarPath string `toml:"staticAvatarPath"`
	StaticFilePath   string `toml:"staticFilePath"`
}

type Config struct {
	MainConfig      `toml:"mainConfig"`
	MysqlConfig     `toml:"mysqlConfig"`
	RedisConfig     `toml:"redisConfig"`
	AutoCodeConfig  `toml:"autoCodeConfig"`
	LogConfig       `toml:"logConfig"`
	KafkaConfig     `toml:"kafkaConfig"`
	StaticSrcConfig `toml:"staticSrcConfig"`
}

var config *Config

// LoadConfig 从环境变量CONFIG_PATH指定的路径加载配置文件
func LoadConfig() error {
	configPath := os.Getenv("CONFIG_PATH")
	fmt.Printf("configPath: %s\n", configPath)
	if configPath == "" {
		return fmt.Errorf("CONFIG_PATH environment variable not set")
	}
	if _, err := toml.DecodeFile(configPath, &config); err != nil {
		return fmt.Errorf("配置文件解析失败: %v", err)
	}
	return nil
}

// GetConfig 获取当前配置，如果未加载则返回空配置
func GetConfig() *Config {
	if config == nil {
		config = new(Config)
	}
	return config
}

// GetConfigOrLoad 获取配置，如果未加载则尝试从环境变量加载
func GetConfigOrLoad() (*Config, error) {
	config = new(Config)
	if err := LoadConfig(); err != nil {
		return nil, err
	}
	return config, nil
}
