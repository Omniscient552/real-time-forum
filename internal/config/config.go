package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	DBPath   string `json:"db_path"`
	HTTPPort string `json:"http_port"`
	Cookie   struct {
		Name     string `json:"name"`
		TTlHours int    `json:"ttl_hours"`
	} `json:"cookie"`
	StaticPath     string   `json:"static_path"`
	AllowedOrigins []string `json:"allowed_origins"`
}

func LoadConfig(configPath string) (*Config, error) {
	if configPath == "" {
		return nil, fmt.Errorf("config path cannot be empty")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("error reading config: %v", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("decoding error config: %v", err)
	}
	return &cfg, nil
}

func (cfg *Config) Addr() string {
	return ":" + cfg.HTTPPort
}
