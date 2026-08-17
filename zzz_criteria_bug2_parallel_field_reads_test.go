package jsonptr_test

import (
	"sync"
	"testing"

	"github.com/Bz-Lxt/jsonptr"
)

func TestParallelFieldReadsStayOnTheirPointer(t *testing.T) {
	doc := []byte(`{"a":1,"b":2}`)
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan string, n)
	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			<-start
			ptr, want := "/a", "1"
			if i%2 == 1 {
				ptr, want = "/b", "2"
			}
			got, err := jsonptr.Get(doc, ptr)
			if err != nil {
				errs <- err.Error()
				return
			}
			if string(got) != want {
				errs <- ptr + " got " + string(got) + " want " + want
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatal(msg)
	}
}
