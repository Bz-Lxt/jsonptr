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

// copyBytes returns a byte slice that owns its backing array, so callers can
// mutate the result without affecting the input document or any other result
// returned by Get. Each Get call must hand back an independent slice;
// otherwise two results taken from the same document alias each other and an
// in-place edit to one leaks into the other.
func copyBytes(src []byte) []byte {
	out := make([]byte, len(src))
	copy(out, src)
	return out
}

func Get(doc []byte, pointer string) (json.RawMessage, error) {
	if pointer == "" {
		return copyBytes(doc), nil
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
	// json.Marshal already returns a fresh, independently owned slice; copy it
	// anyway so the contract ("the returned slice does not alias anything")
	// holds regardless of how node was produced.
	return copyBytes(raw), nil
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
