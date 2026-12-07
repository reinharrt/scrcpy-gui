package app

import (
	"strings"
	"sync"
	"time"
)

type Entry struct {
	ID    int    `json:"id"`
	Time  string `json:"time"`
	Level string `json:"level"`
	Text  string `json:"text"`
}

type Log struct {
	mu      sync.Mutex
	entries []Entry
	pending string
	next    int
}

func (l *Log) appendLocked(level, text string) {
	text = strings.TrimSpace(strings.ToValidUTF8(text, "?"))
	if text == "" {
		return
	}
	if len(text) > 2048 {
		text = string([]rune(text)[:min(512, len([]rune(text)))]) + "..."
	}
	l.next++
	l.entries = append(l.entries, Entry{ID: l.next, Time: time.Now().Format("15:04:05"), Level: level, Text: text})
	if len(l.entries) > 200 {
		l.entries = append([]Entry(nil), l.entries[len(l.entries)-200:]...)
	}
}

func (l *Log) Add(level, text string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.appendLocked(level, text)
}

func (l *Log) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pending += strings.ReplaceAll(string(p), "\r", "\n")
	for {
		line, remaining, found := strings.Cut(l.pending, "\n")
		if !found {
			break
		}
		l.pending = remaining
		level := "info"
		if strings.Contains(line, "ERROR:") {
			level = "error"
		} else if strings.Contains(line, "WARN:") {
			level = "warn"
		}
		l.appendLocked(level, line)
	}
	if len(l.pending) > 4096 {
		l.appendLocked("info", l.pending)
		l.pending = ""
	}
	return len(p), nil
}

func (l *Log) Flush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.appendLocked("info", l.pending)
	l.pending = ""
}

func (l *Log) Entries() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]Entry{}, l.entries...)
}
