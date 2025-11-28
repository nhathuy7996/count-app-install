package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig `yaml:"server"`
	Google GoogleConfig `yaml:"google"`
	Apple  AppleConfig  `yaml:"apple"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}

type GoogleConfig struct {
	CredentialsFile string `yaml:"credentials_file"`
	PackageName     string `yaml:"package_name"`
}

type AppleConfig struct {
	KeyID      string `yaml:"key_id"`       // App Store Connect API Key ID
	IssuerID   string `yaml:"issuer_id"`    // Issuer ID
	KeyFile    string `yaml:"key_file"`     // Path to .p8 private key file
	BundleID   string `yaml:"bundle_id"`    // App Bundle ID (e.g., com.company.app)
	VendorID   string `yaml:"vendor_id"`    // Vendor ID (optional, for sales reports)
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

	// Validate Google config nếu được cấu hình
	if c.Google.CredentialsFile != "" || c.Google.PackageName != "" {
		if c.Google.CredentialsFile == "" {
			return fmt.Errorf("google.credentials_file không được để trống khi sử dụng Google Play")
		}
		if c.Google.PackageName == "" {
			return fmt.Errorf("google.package_name không được để trống khi sử dụng Google Play")
		}
	}

	// Validate Apple config nếu được cấu hình
	if c.Apple.KeyID != "" || c.Apple.IssuerID != "" || c.Apple.KeyFile != "" || c.Apple.BundleID != "" {
		if c.Apple.KeyID == "" {
			return fmt.Errorf("apple.key_id không được để trống khi sử dụng App Store")
		}
		if c.Apple.IssuerID == "" {
			return fmt.Errorf("apple.issuer_id không được để trống khi sử dụng App Store")
		}
		if c.Apple.KeyFile == "" {
			return fmt.Errorf("apple.key_file không được để trống khi sử dụng App Store")
		}
		if c.Apple.BundleID == "" {
			return fmt.Errorf("apple.bundle_id không được để trống khi sử dụng App Store")
		}
	}

	// Kiểm tra file credentials có tồn tại không
	if _, err := os.Stat(c.Google.CredentialsFile); os.IsNotExist(err) {
		return fmt.Errorf("file credentials không tồn tại: %s", c.Google.CredentialsFile)
	}

	return nil
}
