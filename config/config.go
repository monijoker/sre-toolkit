// Package config loads SLO definitions from a yaml file.
package config

import (
	"fmt"
	"io/ioutil"

	"gopkg.in/yaml.v3"
)

// SLO is a single availability SLO based on two PromQL queries.
// $window in the queries is replaced with Window before running them.
type SLO struct {
	Name        string  `yaml:"name"`
	Target      float64 `yaml:"target"` // percent, e.g. 99.9
	Window      string  `yaml:"window"` // Prometheus duration, default 30d
	TotalQuery  string  `yaml:"total_query"`
	ErrorsQuery string  `yaml:"errors_query"`
}

// Config is the top level of the config file.
type Config struct {
	Prometheus string `yaml:"prometheus"`
	SLOs       []SLO  `yaml:"slos"`
}

// Load reads the config file and fills in defaults.
func Load(path string) (*Config, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if cfg.Prometheus == "" {
		cfg.Prometheus = "http://localhost:9090"
	}
	for i := range cfg.SLOs {
		if cfg.SLOs[i].Window == "" {
			cfg.SLOs[i].Window = "30d"
		}
	}
	return &cfg, nil
}
