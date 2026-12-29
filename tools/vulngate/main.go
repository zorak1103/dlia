// coverage-exempt: runs the govulncheck binary; the gate logic is in gate.go

// Command vulngate runs govulncheck and fails when the code calls a vulnerability
// that is not listed in .govulncheck-ignore.
//
// It parses the JSON stream because govulncheck exits 0 in JSON mode whatever it
// finds, and its text mode has no ignore list.
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
)

func run(ctx context.Context) error {
	ignore, err := os.ReadFile(ignoreFile)
	if err != nil {
		return fmt.Errorf("opening the ignore list: %w", err)
	}
	cmd := exec.CommandContext(ctx, "govulncheck", "-json", "./...")
	cmd.Stderr = os.Stderr
	scan, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("running govulncheck: %w", err)
	}
	return gate(bytes.NewReader(scan), bytes.NewReader(ignore), os.Stdout)
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "vulngate:", err)
		os.Exit(1)
	}
}
