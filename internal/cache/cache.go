package cache

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"

	"artifact-cache/internal/cas"
)

type Cache struct {
	cas        *cas.Store
	hashByKeys map[string][sha256.Size]byte
}

var ErrCacheMiss = errors.New("cache miss")

func NewCache(cas *cas.Store) (*Cache, error) {
	c := &Cache{
		cas:        cas,
		hashByKeys: make(map[string][sha256.Size]byte),
	}

	data, err := cas.ReadMetadata("mappings.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return c, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, &c.hashByKeys); err != nil {
		return nil, err
	}

	return c, nil
}

func (c *Cache) Put(key string, data []byte) error {
	hash, err := c.cas.StoreWithHash(data)
	if err != nil {
		return err
	}
	c.hashByKeys[key] = hash
	data, err = json.Marshal(c.hashByKeys)
	if err != nil {
		return err
	}

	return c.cas.WriteMetadata("mappings.json", data)
}

func (c *Cache) Get(key string) ([]byte, error) {
	hash, ok := c.hashByKeys[key]
	if !ok {
		return nil, ErrCacheMiss
	}
	return c.cas.Get(hash)
}
