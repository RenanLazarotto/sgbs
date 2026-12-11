package configuration

import (
	"encoding/json"
	"log"
	"os"
	GameBackup "sgbs/internal/app/game_backup"
)

type (
	Settings struct {
		BackupPath string `json:"backupPath"`
	}

	Config struct {
		Settings      Settings                  `json:"settings"`
		BackupConfigs []GameBackup.BackupConfig `json:"backupConfigs"`
	}
)

func Load(configFile string) *Config {
	if configFile == "" {
		log.Fatal("invalid configuration file")
	}
	
	f, err := os.ReadFile(configFile)
	if err != nil {
		log.Fatalf("failed to load %s", configFile)
	}

	var cfg Config

	if err := json.Unmarshal(f, &cfg); err != nil {
		log.Fatalf("failed to parse %s", configFile)
	}

	return &cfg
}
