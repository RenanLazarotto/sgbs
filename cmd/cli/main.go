package main

import (
	"fmt"
	"sgbs/internal/app/backup"
	"sgbs/internal/pkg/configuration"
	"sgbs/internal/pkg/dependencies"
)

func main() {
	config := configuration.Load()

	dp := dependencies.New(config)

	backupService := dp.BackupService()

	result, err := backupService.CreateBackup(backup.FalconSample)

	fmt.Printf("%v, %v", result, err)

}
