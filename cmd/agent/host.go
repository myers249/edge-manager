package main

import (
	"bufio"
	"errors"
	"github.com/google/uuid"
	"os"
	"runtime"
	"strconv"
	"strings"
)

type AgentInfo struct {
	ID           uuid.UUID
	Hostname     string
	OS           string
	Architecture string
	CPUCores     int
	TotalMemory  uint64
}

func collectInformation() (*AgentInfo, error) {
	name, err := os.Hostname()
	if err != nil {
		return nil, err
	}
	memory, err := getTotalMemory()
	if err != nil {
		return nil, err
	}
	id, err := loadOrCreateNodeID()
	if err != nil {
		return nil, err
	}
	return &AgentInfo{
		ID:           id,
		Hostname:     name,
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
		CPUCores:     runtime.NumCPU(),
		TotalMemory:  memory,
	}, nil
}

func getTotalMemory() (uint64, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text := scanner.Text()
		if strings.HasPrefix(text, "MemTotal:") {
			memoryText := strings.Fields(text)
			var num uint64
			if len(memoryText) > 1 {
				num, err = strconv.ParseUint(strings.Fields(text)[1], 10, 64)
			} else {
				return 0, errors.New("Parse failed")
			}
			if err != nil {
				return 0, err
			}
			return num * 1024, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}
	return 0, errors.New("MemTotal not found")
}
