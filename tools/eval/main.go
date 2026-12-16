// Command eval checks the eval tasks under evals/tasks.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	root := flag.String("root", ".", "repo root")
	flag.Parse()
	tasks, err := LoadTasks(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "eval:", err)
		os.Exit(1)
	}
	fmt.Printf("eval: %d tasks ok\n", len(tasks))
}
