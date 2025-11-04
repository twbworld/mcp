package config

import "encoding/json"

type Config struct {
	Debug            bool     `json:"debug" mapstructure:"debug" yaml:"debug"`
	ProjectName      string   `json:"project_name" mapstructure:"project_name" yaml:"project_name"`
	GinAddr          string   `json:"gin_addr" mapstructure:"gin_addr" yaml:"gin_addr"`
	Domain           string   `json:"domain" mapstructure:"domain" yaml:"domain"`
	StaticDir        string   `json:"static_dir" mapstructure:"static_dir" yaml:"static_dir"`
	GinLogPath       string   `json:"gin_log_path" mapstructure:"gin_log_path" yaml:"gin_log_path"`
	RunLogPath       string   `json:"run_log_path" mapstructure:"run_log_path" yaml:"run_log_path"`
	LogRetentionDays uint     `json:"log_retention_days" mapstructure:"log_retention_days" yaml:"log_retention_days"`
	Tz               string   `json:"tz" mapstructure:"tz" yaml:"tz"`
	Cors             []string `json:"cors" mapstructure:"cors" yaml:"cors"`
	Database         Database `json:"database" mapstructure:"database" yaml:"database"`
	Redis            Redis    `json:"redis" mapstructure:"redis" yaml:"redis"`
	Mall             Mall     `json:"mall" mapstructure:"mall" yaml:"mall"`
	Mcp              Mcp      `json:"mcp" mapstructure:"mcp" yaml:"mcp"`
}

// DeepCopy 使用JSON序列化和反序列化实现Config对象的深度拷贝
func (c *Config) DeepCopy() *Config {
	newConfig := new(Config)
	data, _ := json.Marshal(c)
	_ = json.Unmarshal(data, newConfig)
	return newConfig
}
