package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type ServerConfig struct {
	Name        string `json:"name"`
	Port        uint16 `json:"port"`
	MaxUsers    int    `json:"max_users"`
	AllowGuests bool   `json:"allow_guests"`
}

func defaultConfig() ServerConfig {
	return ServerConfig{
		Name:        "Freedom Server",
		Port:        8080,
		MaxUsers:    2,
		AllowGuests: true,
	}
}

func saveCfgJSON(path string, cfg ServerConfig) error {
	data, err := json.MarshalIndent(cfg, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func loadCfgJSON(path string) (ServerConfig, error) {
	cfg := defaultConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		return ServerConfig{}, err
	}
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return ServerConfig{}, err
	}

	return cfg, err
}

func LoadOrCreate(path string) (ServerConfig, error) {
	cfg, err := loadCfgJSON(path)
	if err == nil {
		return cfg, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		cfg = defaultConfig()
		err = saveCfgJSON(path, cfg)
		if err != nil {
			return cfg, err
		}
		return cfg, nil
	}
	return cfg, err
}

func Validate(cfg ServerConfig) error {
	if strings.TrimSpace(cfg.Name) == "" {
		return fmt.Errorf("Invalid server name %q", cfg.Name)
	}
	if cfg.MaxUsers <= 0 {
		return fmt.Errorf("Invalid Maxuser value %v", cfg.MaxUsers)
	}
	if cfg.Port == 0 {
		return fmt.Errorf("Invalid Port value %v", cfg.Port)
	}
	return nil
}
