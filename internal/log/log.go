package log

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

const maxSize = 10 * 1024 * 1024 // 10MB
const maxBackups = 3

type Logger struct {
	l    *log.Logger
	f    *os.File
	path string
}

func New(path string) (*Logger, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	if err := rotate(path); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	w := io.MultiWriter(f)
	return &Logger{l: log.New(w, "", log.LstdFlags), f: f, path: path}, nil
}

func (l *Logger) Infof(format string, args ...any) {
	l.l.Printf("INFO  "+format, args...)
}

func (l *Logger) Errorf(format string, args ...any) {
	l.l.Printf("ERROR "+format, args...)
}

func (l *Logger) Close() { l.f.Close() }

func rotate(path string) error {
	fi, err := os.Stat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if fi.Size() < maxSize {
		return nil
	}
	for i := maxBackups - 1; i >= 1; i-- {
		src := fmt.Sprintf("%s.%d", path, i)
		dst := fmt.Sprintf("%s.%d", path, i+1)
		os.Rename(src, dst)
	}
	return os.Rename(path, path+".1")
}
