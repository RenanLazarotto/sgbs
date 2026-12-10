package configuration

import (
	"log"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	AppName string `yaml:"app-name"`
}

func Load(filenames ...string) *Config {
	f, err := os.ReadFile("config.yaml")
	if err != nil {
		log.Fatal("failed to load config.yaml")
	}

	var cfg Config
	if err := yaml.Load(f, &cfg); err != nil {
		log.Fatal("failed to parse config.yaml")
	}

	return &cfg
}
