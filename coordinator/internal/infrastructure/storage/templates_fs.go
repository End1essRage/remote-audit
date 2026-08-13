package storage

import (
	"io"
	"io/fs"
)

type FsStorage struct {
	filesystem fs.FS
}

func NewFsStorage(filesystem fs.FS) *FsStorage {
	return &FsStorage{filesystem: filesystem}
}

func (s *FsStorage) Get(name string) ([]byte, error) {
	file, err := s.filesystem.Open(name + ".sh")

	if err != nil {
		return nil, err
	}
	defer file.Close()

	result, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	return result, nil
}
