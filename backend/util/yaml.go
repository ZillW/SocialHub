package util

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

type ElasticsearchInfo struct {
	Address  string `yaml:"address"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

type GCSInfo struct {
	Bucket string `yaml:"bucket"`
}

type TokenInfo struct {
	Secret string `yaml:"secret"`
}

type ApplicationConfig struct {
	ElasticsearchConfig *ElasticsearchInfo `yaml:"elasticsearch"`
	GCSConfig           *GCSInfo           `yaml:"gcs"`
	TokenConfig         *TokenInfo         `yaml:"token"`
}

func LoadApplicationConfig(configDir, configFile string) (*ApplicationConfig, error) {
	path := filepath.Join(configDir, configFile)

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}

	var config ApplicationConfig
	if err := yaml.Unmarshal(content, &config); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	if config.ElasticsearchConfig == nil || config.ElasticsearchConfig.Address == "" {
		return nil, fmt.Errorf("%s: missing elasticsearch.address", path)
	}
	if config.GCSConfig == nil || config.GCSConfig.Bucket == "" {
		return nil, fmt.Errorf("%s: missing gcs.bucket", path)
	}
	if config.TokenConfig == nil || config.TokenConfig.Secret == "" {
		return nil, fmt.Errorf("%s: missing token.secret", path)
	}

	return &config, nil
}