package cas

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreAndGet(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	data := []byte("hello, world")

	hash, err := store.StoreWithHash(data)
	if err != nil {
		t.Fatalf("StoreWithHash failed: %v", err)
	}

	got, err := store.Get(hash)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if !bytes.Equal(got, data) {
		t.Errorf("Get returned %q, want %q", got, data)
	}
}

func TestStoreSameDataProducesSameHash(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	data := []byte("same data")

	hash1, err := store.StoreWithHash(data)
	if err != nil {
		t.Fatalf("First StoreWithHash failed: %v", err)
	}

	hash2, err := store.StoreWithHash(data)
	if err != nil {
		t.Fatalf("Second StoreWithHash failed: %v", err)
	}

	if hash1 != hash2 {
		t.Errorf("Hashes differ: %x != %x", hash1, hash2)
	}
}

func TestGetNonexistentObject(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	hash := sha256.Sum256([]byte("nonexistent"))

	_, err = store.Get(hash)
	if !os.IsNotExist(err) {
		t.Errorf("Expected file-not-found error, got: %v", err)
	}
}

func TestStoreCreatesObjectFile(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	data := []byte("file contents")

	hash, err := store.StoreWithHash(data)
	if err != nil {
		t.Fatalf("StoreWithHash failed: %v", err)
	}

	fileName := filepath.Join(dir, "data", "objects", hex.EncodeToString(hash[:]))
	got, err := os.ReadFile(fileName)
	if err != nil {
		t.Fatalf("Could not read object file: %v", err)
	}

	if !bytes.Equal(got, data) {
		t.Errorf("File contains %q, want %q", got, data)
	}
}

func TestReadAndWriteMetadata(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	name := "test.json"
	data := []byte(`{"key":"value"}`)

	if err := store.WriteMetadata(name, data); err != nil {
		t.Fatalf("WriteMetadata failed: %v", err)
	}

	got, err := store.ReadMetadata(name)
	if err != nil {
		t.Fatalf("ReadMetadata failed: %v", err)
	}

	if !bytes.Equal(got, data) {
		t.Errorf("ReadMetadata returned %q, want %q", got, data)
	}
}

func TestReadMissingMetadata(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	_, err = store.ReadMetadata("nonexistent.json")
	if !os.IsNotExist(err) {
		t.Errorf("Expected file-not-found error, got: %v", err)
	}
}
