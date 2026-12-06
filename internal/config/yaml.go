package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Load strictly decodes and validates a YAML configuration. Paths remain relative to the working directory.
func Load(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()
	var config YAMLConfig
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	if config.Database == nil {
		return nil, fmt.Errorf("config is missing database section")
	}
	if err := config.Database.Validate(); err != nil {
		return nil, err
	}
	return config.Database, nil
}
