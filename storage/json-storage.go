package storage

import (
	"os"

	"github.com/ChumbaJ/goCalendar/logger"
)

type JsonStorage struct {
	*Storage
}

func NewJsonStorage(filename string) *JsonStorage {
	return &JsonStorage{
		&Storage{filename: filename},
	}
}

func (s *JsonStorage) Save(data []byte) error {
	err := os.WriteFile(s.filename, data, 0644)
	if err != nil {
		logger.Error("json storage: save failed")
		return err;
	}

	logger.Info("json storage: save ok")
	return nil;
}

func (s *JsonStorage) Load() ([]byte, error) {
	data, err := os.ReadFile(s.filename);
	if err != nil {
		logger.Error("json storage: load failed")
		return []byte{}, err;
	}

	logger.Info("json storage: load ok")
	return data, nil;
}