package cas

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

type Store struct {
	objectsDirectory  string
	metadataDirectory string
}

func NewStore(directory string) (*Store, error) {
	objectsPath := filepath.Join(directory, "data/objects")
	err := os.MkdirAll(objectsPath, 0755)
	if err != nil {
		return nil, err
	}
	metadataPath := filepath.Join(directory, "data/metadata")
	err = os.MkdirAll(metadataPath, 0755)
	if err != nil {
		return nil, err
	}
	return &Store{
		objectsDirectory:  objectsPath,
		metadataDirectory: metadataPath,
	}, nil
}

func (s *Store) StoreWithHash(data []byte) ([sha256.Size]byte, error) {
	hash := sha256.Sum256(data)
	fileName := filepath.Join(s.objectsDirectory, hex.EncodeToString(hash[:]))
	err := os.WriteFile(fileName, data, 0644)
	return hash, err
}

func (s *Store) Get(hash [sha256.Size]byte) ([]byte, error) {
	fileName := filepath.Join(s.objectsDirectory, hex.EncodeToString(hash[:]))
	return os.ReadFile(fileName)
}

func (s *Store) ReadMetadata(name string) ([]byte, error) {
	metadataFile := filepath.Join(s.metadataDirectory, name)
	return os.ReadFile(metadataFile)
}

func (s *Store) WriteMetadata(name string, data []byte) error {
	metadataFile := filepath.Join(s.metadataDirectory, name)
	return os.WriteFile(metadataFile, data, 0644)
}
