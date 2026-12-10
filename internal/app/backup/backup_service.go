package backup

import (
	"archive/zip"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

type Service interface {
	CreateBackup(config BackupConfig) (BackupFile, error)
}

type backupService struct {
}

func NewService() Service {
	return backupService{}
}

func (b backupService) CreateBackup(config BackupConfig) (BackupFile, error) {
	backupFile, err := os.Create(config.OutputFile)
	if err != nil {
		return BackupFile{}, err
	}

	defer backupFile.Close()

	zw := zip.NewWriter(backupFile)
	defer zw.Close()

	err = filepath.Walk(config.InputPath, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}

		defer file.Close()

		zf, err := zw.Create(info.Name())
		if err != nil {
			return err
		}

		_, err = io.Copy(zf, file)
		if err != nil {
			return err
		}

		return nil
	})
	return BackupFile{
		Path: config.OutputFile,
	}, nil
}
