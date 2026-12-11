package game_backup

import (
	"time"
)

type (
	BackupConfig struct {
		Name         string `json:"name"`
		SaveGamePath string `json:"saveGamePath"`
		BackupName   string `json:"backupName"`
	}

	Backup struct {
		Date       time.Time `json:"date"`
		BackupPath string    `json:"backupPath"`
		BackupName string    `json:"backupName"`
		BackupSize int64     `json:"backupSize"`
	}
)
