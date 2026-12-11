package main

import (
	"fmt"
	"sgbs/internal/pkg/configuration"
	"sgbs/internal/pkg/container"
)

const DEFAULT_CONFIG_FILE string = "config.json"

func main() {
	config := configuration.Load(DEFAULT_CONFIG_FILE)
	container := container.New(config)
	backupService := container.BackupService()

	for _, backupConfig := range config.BackupConfigs {
		result, err := backupService.CreateBackup(backupConfig)

		fmt.Printf("%v, %v", result, err)
	}

}
