package storage

import (
	"archive/zip"
	"errors"
	"io"
	"os"

	"github.com/ChumbaJ/goCalendar/logger"
)

type ZipStorage struct {
	*Storage
}

func NewZipStorage(filename string) *ZipStorage {
	return &ZipStorage{&Storage{filename: filename}}
}

func (z *ZipStorage) Save(data []byte) error {
	f, err := os.Create(z.filename);
	if err != nil {
		logger.Error("zip storage: create file failed")
		return err
	}
	defer f.Close();

	zw := zip.NewWriter(f);
	defer func() {
		if cerr := zw.Close(); cerr != nil {
			logger.Error("zip storage: writer close failed")
		}
	}()

	w, err := zw.Create("data")
	if err != nil {
		logger.Error("zip storage: create entry failed")
		return err
	}
	if _, err = w.Write(data); err != nil {
		logger.Error("zip storage: write failed")
		return err
	}

	logger.Info("zip storage: save ok")
	return nil;
}

func (z *ZipStorage) Load() ([]byte, error) {
	r, err := zip.OpenReader(z.filename);
	if err != nil {
		logger.Error("zip storage: open reader failed")
		return nil, err
	}
	defer r.Close();

	if len(r.File) == 0 { 
		logger.Error("zip storage: archive is empty")
		return nil, errors.New("arhive is empty")	
	}

	file := r.File[0];
	rc, err := file.Open();
	if err != nil {
		logger.Error("zip storage: open file failed")
		return nil, err
	}
	defer rc.Close();

	data, err := io.ReadAll(rc)
	if err != nil {
		logger.Error("zip storage: read failed")
		return nil, err
	}
	logger.Info("zip storage: load ok")
	return data, nil;
}