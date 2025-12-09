package storage

import (
	"fmt"
	"go.uber.org/zap"
	"sync"
)

type IStorage interface {
	Set(key string, value string) error
	Get(key string) (string, error)
	Delete(key string) error
}

type Storage struct {
	mu     sync.RWMutex
	store  map[string]string
	logger *zap.Logger
}

func New(logger *zap.Logger) IStorage {
	return &Storage{
		store:  make(map[string]string),
		logger: logger,
	}
}

func (s *Storage) Set(key string, value string) error {
	s.logger.Info("Setting the key and value in storage", zap.String("key", key), zap.String("value", value))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store[key] = value
	return nil
}

func (s *Storage) Get(key string) (string, error) {
	s.logger.Info("Getting the key ion storage", zap.String("key", key))
	val, ok := func() (string, bool) {
		s.mu.RLock()
		defer s.mu.RUnlock()
		val, ok := s.store[key]
		return val, ok
	}()

	if !ok {
		err := fmt.Errorf("there's no such key %s", key)
		s.logger.Error("Failed to get", zap.Error(err))
		return "", err
	}
	return val, nil
}

func (s *Storage) Delete(key string) error {
	s.logger.Info("Deleting the value by key in storage", zap.String("key", key))
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.store, key)
	return nil
}
