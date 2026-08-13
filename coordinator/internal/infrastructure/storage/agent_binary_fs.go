package storage

import (
	"io"
	"io/fs"
)

type BinaryProvider struct {
	filesystem fs.FS
	binaryName string
}

func NewBinaryProvider(filesystem fs.FS, binaryName string) *BinaryProvider {
	return &BinaryProvider{filesystem: filesystem, binaryName: binaryName}
}

func (s *BinaryProvider) Get() ([]byte, error) {
	file, err := s.filesystem.Open(s.binaryName)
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
