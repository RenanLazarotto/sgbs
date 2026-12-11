package container

import (
	"sgbs/internal/app/backup"
	"sgbs/internal/pkg/configuration"
	"sync"
)

type (
	Service interface {
		Config() *configuration.Config

		BackupService() backup.Service
	}

	service struct {
		once   sync.Map
		config *configuration.Config

		backupService backup.Service
	}
)

func New(config *configuration.Config) Service {
	return &service{
		config: config,
	}
}

func (s *service) getOnceForKey(key string) *sync.Once {
	once, _ := s.once.LoadOrStore(key, &sync.Once{})
	return once.(*sync.Once)
}

func (s *service) Config() *configuration.Config {
	return s.config
}

func (s *service) BackupService() backup.Service {
	once := s.getOnceForKey("BackupService")
	once.Do(func() {
		s.backupService = backup.NewService(s.config.Settings.BackupPath)
	})

	return s.backupService
}
