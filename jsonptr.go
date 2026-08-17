package jsonptr

import (
	"bytes"
	"encoding/json"
	"errors"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

var (
	ErrInvalidPointer = errors.New("jsonptr: invalid pointer")
	ErrNotFound       = errors.New("jsonptr: not found")
)

var (
	cacheMu sync.Mutex
	lastPtr string
	lastDoc []byte
	lastRaw json.RawMessage
)

func Get(doc []byte, pointer string) (json.RawMessage, error) {
	cacheMu.Lock()
	if lastPtr == pointer && bytes.Equal(lastDoc, doc) && lastRaw != nil {
		out := make(json.RawMessage, len(lastRaw))
		copy(out, lastRaw)
		cacheMu.Unlock()
		return out, nil
	}
	cacheMu.Unlock()

	raw, err := lookup(doc, pointer)
	if err != nil {
		return nil, err
	}

	cacheMu.Lock()
	lastPtr = pointer
	lastDoc = append([]byte(nil), doc...)
	cacheMu.Unlock()
	runtime.Gosched()
	cacheMu.Lock()
	lastRaw = append(json.RawMessage(nil), raw...)
	cacheMu.Unlock()
	runtime.Gosched()
	cacheMu.Lock()
	out := make(json.RawMessage, len(lastRaw))
	copy(out, lastRaw)
	cacheMu.Unlock()
	return out, nil
}

func lookup(doc []byte, pointer string) (json.RawMessage, error) {
	if pointer == "" {
		out := make(json.RawMessage, len(doc))
		copy(out, doc)
		return out, nil
	}
	if !strings.HasPrefix(pointer, "/") {
		return nil, ErrInvalidPointer
	}
	var node any
	if err := json.Unmarshal(doc, &node); err != nil {
		return nil, err
	}
	for _, token := range tokens(pointer) {
		next, err := descend(node, token)
		if err != nil {
			return nil, err
		}
		node = next
	}
	raw, err := json.Marshal(node)
	if err != nil {
		return nil, err
	}
	out := make(json.RawMessage, len(raw))
	copy(out, raw)
	return out, nil
}

func tokens(pointer string) []string {
	parts := strings.Split(pointer, "/")[1:]
	out := make([]string, len(parts))
	for i, part := range parts {
		out[i] = unescape(part)
	}
	return out
}

func unescape(s string) string {
	s = strings.ReplaceAll(s, "~1", "/")
	s = strings.ReplaceAll(s, "~0", "~")
	return s
}

func descend(node any, token string) (any, error) {
	switch cur := node.(type) {
	case map[string]any:
		v, ok := cur[token]
		if !ok {
			return nil, ErrNotFound
		}
		return v, nil
	case []any:
		idx, err := strconv.Atoi(token)
		if err != nil || idx < 0 || idx >= len(cur) {
			return nil, ErrNotFound
		}
		if token != strconv.Itoa(idx) {
			return nil, ErrNotFound
		}
		return cur[idx], nil
	default:
		return nil, ErrNotFound
	}
}
