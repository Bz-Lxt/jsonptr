package main

import (
	"fmt"
	"io"
	"os"

	"github.com/Bz-Lxt/jsonptr"
)

func main() {
	pointer := ""
	if len(os.Args) > 1 {
		pointer = os.Args[1]
	}
	doc, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	raw, err := jsonptr.Get(doc, pointer)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(raw))
}
