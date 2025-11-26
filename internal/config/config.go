package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig `yaml:"server"`
	Google GoogleConfig `yaml:"google"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}

type GoogleConfig struct {
	CredentialsFile string `yaml:"credentials_file"`
	PackageName     string `yaml:"package_name"`
}

// LoadConfig đọc file cấu hình từ path
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("không thể đọc file config: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("không thể parse config: %w", err)
	}

	return &config, nil
}

// Validate kiểm tra tính hợp lệ của config
func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("port không hợp lệ: %d", c.Server.Port)
	}

	if c.Google.CredentialsFile == "" {
		return fmt.Errorf("credentials_file không được để trống")
	}

	if c.Google.PackageName == "" {
		return fmt.Errorf("package_name không được để trống")
	}

	// Kiểm tra file credentials có tồn tại không
	if _, err := os.Stat(c.Google.CredentialsFile); os.IsNotExist(err) {
		return fmt.Errorf("file credentials không tồn tại: %s", c.Google.CredentialsFile)
	}

	return nil
}
