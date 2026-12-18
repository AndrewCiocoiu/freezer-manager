package wal

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/AndrewCiocoiu/freezer-manager/internal/service"
)

type Log struct {
	mu   sync.Mutex
	file *os.File
}

func NewWAL(filename string) (*Log, error) {
	f, err := os.OpenFile(fmt.Sprintf("data/%s", filename), os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("open wal file: %w", err)
	}

	return &Log{file: f}, nil
}

func (l *Log) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.file.Close()
}

func (l *Log) Append(e service.Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	data, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("marshal conversion: %v", err)
	}
	data = append(data, '\n')

	if _, err := l.file.Write(data); err != nil {
		return fmt.Errorf("write wal: %w", err)
	}

	if err := l.file.Sync(); err != nil {
		return fmt.Errorf("sync wal: %w", err)
	}

	return nil
}
