package storage

import (
	"archive/zip"
	"errors"
	"io"
	"os"
)

type ZipStorage struct {
	*Storage
}

func NewZipStorage(filename string) *ZipStorage {
	return &ZipStorage{&Storage{filename: filename}}
}

func (z *ZipStorage) Save(data []byte) error {
	f, err := os.Create(z.filename);
	defer f.Close();

	zw := zip.NewWriter(f);
	defer zw.Close();

	w, err := zw.Create("data")
	_, err = w.Write(data);

	return err;
}

func (z *ZipStorage) Load() ([]byte, error) {
	r, _ := zip.OpenReader(z.filename);
	defer r.Close();

	if len(r.File) == 0 { return nil, errors.New("arhive is empty")  }

	file := r.File[0];
	rc, _ := file.Open();
	defer rc.Close();

	return io.ReadAll(rc);
}