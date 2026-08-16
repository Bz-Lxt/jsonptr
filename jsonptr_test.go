package jsonptr

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

func TestGetObjectArray(t *testing.T) {
	doc := []byte(`{"a":[{"b":1}]}`)
	got, err := Get(doc, "/a/0/b")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "1" {
		t.Fatalf("want 1, got %s", got)
	}
}

func TestGetMissing(t *testing.T) {
	doc := []byte(`{"a":1}`)
	_, err := Get(doc, "/missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestGetInvalidPointer(t *testing.T) {
	doc := []byte(`{"a":1}`)
	_, err := Get(doc, "a")
	if !errors.Is(err, ErrInvalidPointer) {
		t.Fatalf("want ErrInvalidPointer, got %v", err)
	}
}

func TestGetEmptyPointerCopy(t *testing.T) {
	doc := []byte(`{"a":1}`)
	got, err := Get(doc, "")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, doc) {
		t.Fatalf("want whole document, got %s", got)
	}
	got[2] = 'z'
	again, err := Get(doc, "")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, doc) {
		t.Fatalf("mutated copy leaked into next get, got %s", again)
	}
}

func TestGetReturnedCopy(t *testing.T) {
	doc := []byte(`{"a":[{"b":1}]}`)
	got, err := Get(doc, "/a/0/b")
	if err != nil {
		t.Fatal(err)
	}
	got[0] = '9'
	again, err := Get(doc, "/a/0/b")
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != "1" {
		t.Fatalf("mutated raw leaked, got %s", again)
	}
}

func TestGetEscape(t *testing.T) {
	doc := []byte(`{"a/b":1,"m~n":2}`)
	got, err := Get(doc, "/a~1b")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "1" {
		t.Fatalf("want 1, got %s", got)
	}
	got, err = Get(doc, "/m~0n")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "2" {
		t.Fatalf("want 2, got %s", got)
	}
}

func TestGetArrayBounds(t *testing.T) {
	doc := []byte(`{"a":[10]}`)
	_, err := Get(doc, "/a/1")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	_, err = Get(doc, "/a/-1")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	got, err := Get(doc, "/a/0")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "10" {
		t.Fatalf("want 10, got %s", got)
	}
}

func TestGetEmptyKey(t *testing.T) {
	doc := []byte(`{"":7}`)
	got, err := Get(doc, "/")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "7" {
		t.Fatalf("want 7, got %s", got)
	}
}

func TestGetEmptyDocNoPanic(t *testing.T) {
	_, err := Get(nil, "/a")
	if err == nil {
		t.Fatal("empty doc should fail")
	}
	if errors.Is(err, ErrInvalidPointer) {
		t.Fatal("empty doc is not an invalid pointer")
	}
}

func TestGetRootTypes(t *testing.T) {
	got, err := Get([]byte(`"hi"`), "")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `"hi"` {
		t.Fatalf("got %s", got)
	}
	_, err = Get([]byte(`true`), "/x")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestGetNestedObject(t *testing.T) {
	doc := []byte(`{"a":{"b":{"c":[false]}}}`)
	got, err := Get(doc, "/a/b/c/0")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "false" {
		t.Fatalf("want false, got %s", got)
	}
	var v any
	if err := json.Unmarshal(got, &v); err != nil {
		t.Fatal(err)
	}
}
