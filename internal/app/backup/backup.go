package backup

import (
	"fmt"
	"os"
)

type (
	BackupConfig struct {
		InputPath  string
		OutputFile string
	}

	BackupFile struct {
		Path string
	}
)

var userProfile string = os.Getenv("USERPROFILE")

var FalconSample = BackupConfig{
	InputPath:  fmt.Sprintf("%s\\AppData\\Local\\Falcon\\Saved\\SaveGames", userProfile),
	OutputFile: fmt.Sprintf("%s\\falcon-backup.zip", userProfile),
}
