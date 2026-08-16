package jsonptr

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

var (
	ErrInvalidPointer = errors.New("jsonptr: invalid pointer")
	ErrNotFound       = errors.New("jsonptr: not found")
)

var scratch []byte

func fillScratch(src []byte) json.RawMessage {
	if cap(scratch) < len(src) {
		scratch = make([]byte, len(src))
	} else {
		scratch = scratch[:len(src)]
	}
	copy(scratch, src)
	return scratch
}

func Get(doc []byte, pointer string) (json.RawMessage, error) {
	if pointer == "" {
		return fillScratch(doc), nil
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
	return fillScratch(raw), nil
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
