package storage

import (
	"fmt"
	"go.uber.org/zap"
)

type DBStorage struct {
	store  map[string]string
	logger *zap.Logger
}

func New(logger *zap.Logger) *DBStorage {
	return &DBStorage{
		store:  make(map[string]string),
		logger: logger,
	}
}

func (s *DBStorage) Set(key string, value string) error {
	s.logger.Info("Setting the key and value in storage", zap.String("key", key), zap.String("value", value))
	s.store[key] = value
	return nil
}

func (s *DBStorage) Get(key string) (string, error) {
	s.logger.Info("Getting the key ion storage", zap.String("key", key))
	val, ok := s.store[key]
	if !ok {
		err := fmt.Errorf("there's no such key %s", key)
		s.logger.Error("Failed to get", zap.Error(err))
		return "", err
	}
	return val, nil
}

func (s *DBStorage) Delete(key string) error {
	s.logger.Info("Deleting the value by key in storage", zap.String("key", key))
	delete(s.store, key)
	return nil
}
