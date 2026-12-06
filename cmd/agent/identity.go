package main

import (
	"errors"
	"github.com/google/uuid"
	"os"
	"path/filepath"
)

func loadOrCreateNodeIDAt(path string) (uuid.UUID, error) {
	err := os.MkdirAll(path, 0700)
	if err != nil {
		return uuid.Nil, err
	}
	file := filepath.Join(path, "node-id")
	data, err := os.ReadFile(file)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			id := uuid.New()
			data = []byte(id.String())
			err := os.WriteFile(file, data, 0600)
			if err != nil {
				return uuid.Nil, err
			}
		} else {
			return uuid.Nil, err
		}
	}
	id, err := uuid.ParseBytes(data)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil

}

func loadOrCreateNodeID() (uuid.UUID, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return uuid.Nil, err
	}
	path := filepath.Join(configDir, "edge-manager")
	return loadOrCreateNodeIDAt(path)
}
