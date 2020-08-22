package config

import (
	"fmt"
	"io/ioutil"

	"gopkg.in/yaml.v3"
)

type SLO struct {
	Name        string  `yaml:"name"`
	Target      float64 `yaml:"target"`
	Window      string  `yaml:"window"`
	TotalQuery  string  `yaml:"total_query"`
	ErrorsQuery string  `yaml:"errors_query"`
}

type Config struct {
	Prometheus string `yaml:"prometheus"`
	SLOs       []SLO  `yaml:"slos"`
}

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
