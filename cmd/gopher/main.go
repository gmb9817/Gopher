package main

import (
	"fmt"
	"os"

	"github.com/sirin-interact/gopher/internal/platform/buildinfo"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println("gopher", buildinfo.String())
		return
	}
	fmt.Fprintln(os.Stderr, "usage: gopher version")
	os.Exit(2)
}
