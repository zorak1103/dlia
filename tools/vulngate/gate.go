package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

const ignoreFile = ".govulncheck-ignore"

type message struct {
	Config  *struct{} `json:"config"`
	Finding *struct {
		OSV   string `json:"osv"`
		Trace []struct {
			Function string `json:"function"`
		} `json:"trace"`
	} `json:"finding"`
}

// called returns the IDs of the vulnerabilities whose symbols the code calls,
// which is what govulncheck's text mode fails on. Input without a config message
// is an error, so unreadable output can't pass as "no findings".
func called(r io.Reader) ([]string, error) {
	dec := json.NewDecoder(r)
	sawConfig := false
	var ids []string
	for {
		var m message
		if err := dec.Decode(&m); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decoding govulncheck output: %w", err)
		}
		sawConfig = sawConfig || m.Config != nil
		if f := m.Finding; f != nil && len(f.Trace) > 0 && f.Trace[0].Function != "" {
			ids = append(ids, f.OSV)
		}
	}
	if !sawConfig {
		return nil, errors.New("govulncheck output has no config message")
	}
	slices.Sort(ids)
	return slices.Compact(ids), nil
}

// ignored reads one ID per line. Text after # is a comment.
func ignored(r io.Reader) (map[string]bool, error) {
	ids := map[string]bool{}
	s := bufio.NewScanner(r)
	for s.Scan() {
		id, _, _ := strings.Cut(s.Text(), "#")
		if id = strings.TrimSpace(id); id != "" {
			ids[id] = true
		}
	}
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", ignoreFile, err)
	}
	return ids, nil
}

// gate reports every called vulnerability to w and returns an error if one of
// them is not ignored.
func gate(scan, ignore io.Reader, w io.Writer) error {
	ids, err := called(scan)
	if err != nil {
		return err
	}
	skip, err := ignored(ignore)
	if err != nil {
		return err
	}
	failed := 0
	for _, id := range ids {
		status := "ignored"
		if !skip[id] {
			status = "NOT IGNORED"
			failed++
		}
		_, _ = fmt.Fprintf(w, "%s: %s (https://pkg.go.dev/vuln/%s)\n", id, status, id)
	}
	if failed > 0 {
		return fmt.Errorf("%d called vulnerabilities are not in %s; run 'govulncheck ./...' for the call traces", failed, ignoreFile)
	}
	_, _ = fmt.Fprintf(w, "vulngate: %d called vulnerabilities, all ignored\n", len(ids))
	return nil
}
