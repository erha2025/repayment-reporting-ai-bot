package etc

import (
	"fmt"
	"log"
	"strings"

	"github.com/spf13/viper"
)

// Config 全局配置结构体
type Config struct {
	Server ServerConfig `mapstructure:"server"`
	Models ModelsConfig `mapstructure:"models"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

// ModelsConfig 模型配置
type ModelsConfig struct {
	Default     ModelConfig `mapstructure:"default"`
	Siliconflow ModelConfig `mapstructure:"siliconflow"`
}

// ModelConfig 单个模型配置
type ModelConfig struct {
	Provider    string  `mapstructure:"provider"`
	BaseURL     string  `mapstructure:"base_url"`
	APIKey      string  `mapstructure:"api_key"`
	Model       string  `mapstructure:"model"`
	MaxTokens   int     `mapstructure:"max_tokens"`
	Temperature float64 `mapstructure:"temperature"`
}

var GlobalConfig *Config

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	// 设置环境变量前缀和自动读取
	v.SetEnvPrefix("APP")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 读取配置文件
	if err := v.ReadInConfig(); err != nil {
		log.Printf("读取配置文件失败: %v", err)
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 将配置映射到结构体
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		log.Printf("解析配置失败: %v", err)
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	log.Printf("配置加载成功: Server=%s:%d", cfg.Server.Host, cfg.Server.Port)
	return &cfg, nil
}

// GetDefaultModelConfig 获取默认模型配置
func (c *Config) GetDefaultModelConfig() ModelConfig {
	return c.Models.Default
}

// GetSiliconflowModelConfig 获取 Siliconflow 模型配置
func (c *Config) GetSiliconflowModelConfig() ModelConfig {
	return c.Models.Siliconflow
}

// GetListenAddress 获取服务器监听地址
func (c *Config) GetListenAddress() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}
