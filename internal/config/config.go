package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	NetworkEndpoint        string   `json:"network_endpoint"`
	DefaultNoNetwork       bool     `json:"default_no_network"`
	NetworkCacheTTLMinutes int      `json:"network_cache_ttl_minutes"`
	ExtraChinaTerms        []string `json:"extra_china_terms"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, nil
		}
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func ExampleJSON() string {
	return `{
  "network_endpoint": "https://ipinfo.io/json",
  "default_no_network": false,
  "network_cache_ttl_minutes": 5,
  "extra_china_terms": []
}
`
}

func Init(path string, force bool) error {
	if path == "" {
		return fmt.Errorf("config path is empty")
	}
	if _, err := os.Stat(path); err == nil && !force {
		return fmt.Errorf("config already exists: %s", path)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(ExampleJSON()), 0600)
}

func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "envsentinel", "config.json")
}

func (c Config) NetworkCacheTTL() time.Duration {
	if c.NetworkCacheTTLMinutes <= 0 {
		return 5 * time.Minute
	}
	return time.Duration(c.NetworkCacheTTLMinutes) * time.Minute
}
