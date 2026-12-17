// Command trustmap inspects certificate trust relationships.
package main

import (
	"fmt"
	"io"
	"os"
)

const usage = "Usage: trustmap version | --help\nUse only on systems you own or are authorized to assess.\n"

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 {
		switch args[0] {
		case "version", "--version":
			_, _ = fmt.Fprintln(stdout, "trustmap dev (M0)")
			return 0
		case "--help", "-h":
			_, _ = fmt.Fprint(stdout, usage)
			return 0
		}
	}
	_, _ = fmt.Fprint(stderr, usage)
	return 2
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
