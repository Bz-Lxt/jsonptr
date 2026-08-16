package jsonptr

import (
	"bytes"
	"testing"
)

// Regression: two results from the same document/path must be independently
// owned. Mutating one in place must not leak into the other.
func TestGetResultsAreIndependent(t *testing.T) {
	doc := []byte(`{"a":[{"b":1}]}`)
	got1, err := Get(doc, "/a/0/b")
	if err != nil {
		t.Fatal(err)
	}
	got2, err := Get(doc, "/a/0/b")
	if err != nil {
		t.Fatal(err)
	}
	got1[0] = '9'
	if !bytes.Equal(got2, []byte("1")) {
		t.Fatalf("first result leaked into second: got2=%s", got2)
	}
}

// Regression for the whole-document path with two live results.
func TestGetRootResultsAreIndependent(t *testing.T) {
	doc := []byte(`{"a":1}`)
	got1, err := Get(doc, "")
	if err != nil {
		t.Fatal(err)
	}
	got2, err := Get(doc, "")
	if err != nil {
		t.Fatal(err)
	}
	got1[2] = 'z'
	if !bytes.Equal(got2, doc) {
		t.Fatalf("first root result leaked into second: got2=%s", got2)
	}
}
