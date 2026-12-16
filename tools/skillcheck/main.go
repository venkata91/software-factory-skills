// Command skillcheck checks that the skills on disk, registry.json and
// marketplace.json agree, and that worker skills never deliver.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	root := flag.String("root", ".", "repo root")
	flag.Parse()
	errs := Check(*root)
	for _, e := range errs {
		fmt.Fprintln(os.Stderr, e)
	}
	if len(errs) > 0 {
		fmt.Fprintf(os.Stderr, "skillcheck: %d problems\n", len(errs))
		os.Exit(1)
	}
	fmt.Println("skillcheck: ok")
}
