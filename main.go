package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: gcdlcm <int> [int...]")
		os.Exit(2)
	}
	for _, raw := range os.Args[1:] {
		if _, err := strconv.ParseInt(raw, 10, 64); err != nil {
			fmt.Fprintf(os.Stderr, "invalid integer %q\n", raw)
			os.Exit(2)
		}
	}
	fmt.Println("not implemented")
}
