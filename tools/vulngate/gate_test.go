package main

import (
	"io"
	"strings"
	"testing"
)

// The pretty-printed stream govulncheck really emits: GO-1 is called, GO-2 is
// only present in a required module.
const scan = `{
  "config": {}
}
{
  "finding": {
    "osv": "GO-1",
    "trace": [
      { "module": "m", "function": "F" }
    ]
  }
}
{
  "finding": {
    "osv": "GO-2",
    "trace": [
      { "module": "m" }
    ]
  }
}`

func TestGate(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		scan, ignore string
		wantErr      bool
	}{
		"called vulnerability fails":        {scan, "", true},
		"another ID ignored still fails":    {scan, "GO-2\n", true},
		"commented-out ID still fails":      {scan, "# GO-1\n", true},
		"ignored vulnerability passes":      {scan, "# why\nGO-1  # reason\n", false},
		"no findings passes":                {`{"config":{}}`, "", false},
		"uncalled vulnerability passes":     {`{"config":{}}{"finding":{"osv":"GO-2","trace":[{}]}}`, "", false},
		"empty output is an error":          {"", "", true},
		"tool error output is an error":     {"govulncheck: loading packages", "", true},
		"output without config is an error": {`{"progress":{}}`, "", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if err := gate(strings.NewReader(tc.scan), strings.NewReader(tc.ignore), io.Discard); (err != nil) != tc.wantErr {
				t.Errorf("gate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
