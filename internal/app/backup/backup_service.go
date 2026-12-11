package backup

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	GameBackup "sgbs/internal/app/game_backup"
	"time"
)

type Service interface {
	CreateBackup(backupConfig GameBackup.BackupConfig) (GameBackup.Backup, error)
}

type backupService struct {
	backupPath string
}

func NewService(backupPath string) Service {
	return &backupService{
		backupPath: backupPath,
	}
}

func (b backupService) CreateBackup(backupConfig GameBackup.BackupConfig) (GameBackup.Backup, error) {
	var backupPath string = fmt.Sprintf("%s\\%s.zip", b.backupPath, backupConfig.BackupName)
	backupFile, err := os.Create(backupPath)
	if err != nil {
		return GameBackup.Backup{}, nil
	}
	defer backupFile.Close()

	zw := zip.NewWriter(backupFile)

	err = filepath.Walk(backupConfig.SaveGamePath, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		relativePath, err := filepath.Rel(backupConfig.SaveGamePath, path)
		if err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}

		defer file.Close()

		zf, err := zw.Create(relativePath)
		if err != nil {
			return err
		}

		_, err = io.Copy(zf, file)
		if err != nil {
			return err
		}

		return nil
	})

	zw.Close()

	backupInfo, err := backupFile.Stat()
	if err != nil {
		return GameBackup.Backup{}, err
	}

	return GameBackup.Backup{
		Date:       time.Now(),
		BackupPath: backupPath,
		BackupName: backupInfo.Name(),
		BackupSize: backupInfo.Size(),
	}, nil
}
