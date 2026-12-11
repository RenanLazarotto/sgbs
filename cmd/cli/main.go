package main

import (
	"fmt"
	"log"
	"os"
	"sgbs/internal/pkg/configuration"
	"sgbs/internal/pkg/container"
)

const CONFIG_FILE string = "config.json"

func main() {
	// First check if there is a configuration file to load
	if _, err := os.Stat(CONFIG_FILE); err != nil {
		switch {
		case os.IsNotExist(err):
			log.Fatalf("configuration file not found.")
		default:
			log.Fatal(err.Error())
		}
	}

	// Then load the configuration file
	config := configuration.Load(CONFIG_FILE)

	// Check if the backup path exists
	if _, err := os.Stat(config.Settings.BackupPath); err != nil && os.IsNotExist(err) {
		// Backup path doesn't exist, create it
		if err := os.Mkdir(config.Settings.BackupPath, os.ModePerm); err != nil {
			log.Fatal(err)
		}
	}

	container := container.New(config)
	backupService := container.BackupService()

	for _, backupConfig := range config.BackupConfigs {
		result, err := backupService.CreateBackup(backupConfig)

		fmt.Printf("%v, %v\n", result, err)
	}
}
