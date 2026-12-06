package main

import (
	"github.com/google/uuid"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOrCreateNodeIDGeneratesAndPersists(t *testing.T) {
	dir := t.TempDir()

	id, err := loadOrCreateNodeIDAt(dir)
	if err != nil {
		t.Fatal(err)
	}

	if id == uuid.Nil {
		t.Fatal("Expected a valid UUID, got nil UUID")
	}

	data, err := os.ReadFile(filepath.Join(dir, "node-id"))
	if err != nil {
		t.Fatal(err)
	}

	storedID, err := uuid.Parse(string(data))
	if err != nil {
		t.Fatalf("Stored UUID is invalid: %v", err)
	}

	if storedID != id {
		t.Errorf("Expected stored UUID %s, got %s", id, storedID)
	}
}

func TestLoadOrCreateNodeIDReusesExisting(t *testing.T) {
	dir := t.TempDir()

	firstID, err := loadOrCreateNodeIDAt(dir)
	if err != nil {
		t.Fatal(err)
	}

	secondID, err := loadOrCreateNodeIDAt(dir)
	if err != nil {
		t.Fatal(err)
	}

	if firstID != secondID {
		t.Errorf("Expected UUID %s, got %s", firstID, secondID)
	}
}

func TestLoadOrCreateNodeIDInvalidFile(t *testing.T) {
	dir := t.TempDir()

	err := os.WriteFile(filepath.Join(dir, "node-id"), []byte("not-a-valid-uuid"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	id, err := loadOrCreateNodeIDAt(dir)

	if err == nil {
		t.Fatal("Expected an error for invalid UUID file")
	}

	if id != uuid.Nil {
		t.Errorf("Expected uuid.Nil, got %s", id)
	}
}

func TestLoadOrCreateNodeIDFilesystemError(t *testing.T) {
	dir := t.TempDir()

	file := filepath.Join(dir, "not-a-directory")
	err := os.WriteFile(file, []byte("test"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	id, err := loadOrCreateNodeIDAt(file)

	if err == nil {
		t.Fatal("Expected filesystem error")
	}

	if id != uuid.Nil {
		t.Errorf("Expected uuid.Nil, got %s", id)
	}
}
