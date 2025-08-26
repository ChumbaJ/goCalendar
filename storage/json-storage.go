package storage

import (
	"os"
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
		return err;
	}

	return nil;
}

func (s *JsonStorage) Load() ([]byte, error) {
	data, err := os.ReadFile(s.filename);
	if err != nil {
		return []byte{}, err;
	}

	return data, nil;
}