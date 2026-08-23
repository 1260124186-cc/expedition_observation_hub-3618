package audit

import (
	"fmt"
	"sync"
	"time"
)

type Logger struct {
	mu    sync.Mutex
	lines []string
}

func New() *Logger { return &Logger{lines: make([]string, 0, 64)} }
func (l *Logger) Record(kind, id string, at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf("%s %s %s", at.Format(time.RFC3339Nano), kind, id))
}
