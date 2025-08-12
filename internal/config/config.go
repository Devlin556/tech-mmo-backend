package config

import (
	"errors"
	"io/ioutil"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	HTTPAddr    string    `yaml:"http_addr"`
	PostgresDSN string    `yaml:"postgres_dsn"`
	ContentDir  string    `yaml:"content_dir"`
	Log         LogConfig `yaml:"log"`
}

type LogConfig struct {
	Level  string `yaml:"level"`  // debug|info|warn|error
	Format string `yaml:"format"` // pretty|json
}

// Load reads configuration from a single root-level file.
// Search order: ENV CONFIG_PATH, ../config.yaml, ./config.yaml
func Load() (*Config, error) {
	candidates := []string{}
	if p := os.Getenv("CONFIG_PATH"); p != "" {
		candidates = append(candidates, p)
	}
	candidates = append(candidates, filepath.Clean(filepath.Join("..", "config.yaml")))
	candidates = append(candidates, "config.yaml")

	var content []byte
	var err error
	var used string
	for _, c := range candidates {
		if b, e := ioutil.ReadFile(c); e == nil {
			content = b
			used = c
			break
		}
	}
	if content == nil {
		return nil, errors.New("config file not found; set CONFIG_PATH or create config.yaml in repo root")
	}
	_ = used // reserved for logging if needed

	cfg := &Config{}
	if err = yaml.Unmarshal(content, cfg); err != nil {
		return nil, err
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	if cfg.ContentDir == "" {
		// default to repo root content directory relative to the running server binary (./server)
		cfg.ContentDir = filepath.Clean(filepath.Join("..", "content"))
	}
	return cfg, nil
}
