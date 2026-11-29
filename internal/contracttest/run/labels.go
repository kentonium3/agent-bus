package run

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sync"
)

var labelPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`)

type labelScopeKey struct{}

type labelKey struct{ scope, name string }

func scopedLabel(ctx context.Context, label string) labelKey {
	scope, _ := ctx.Value(labelScopeKey{}).(string)
	return labelKey{scope, label}
}

type labels struct {
	mu      sync.Mutex
	entries map[labelKey]labelEntry
}

type labelEntry struct {
	stderr   []byte
	finished bool
}

func (l *labels) reserve(key labelKey) error {
	if !labelPattern.MatchString(key.name) {
		return errors.New("invalid CLI label")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.entries == nil {
		l.entries = make(map[labelKey]labelEntry)
	}
	if _, exists := l.entries[key]; exists {
		return fmt.Errorf("duplicate label %s", key.name)
	}
	l.entries[key] = labelEntry{}
	return nil
}

func (l *labels) capture(key labelKey, stderr []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries[key] = labelEntry{stderr, true}
}

func (l *labels) lookup(key labelKey) ([]byte, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry := l.entries[key]
	return entry.stderr, entry.finished
}
