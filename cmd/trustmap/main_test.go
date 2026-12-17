package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		args     []string
		code     int
		out, err string
	}{
		{[]string{"version"}, 0, "trustmap dev (M0)\n", ""},
		{[]string{"--help"}, 0, usage, ""},
		{nil, 2, "", usage},
		{[]string{"probe", "sensitive-input"}, 2, "", usage},
		{[]string{"version", "extra"}, 2, "", usage},
	} {
		var out, err bytes.Buffer
		if code := run(tc.args, &out, &err); code != tc.code || out.String() != tc.out || err.String() != tc.err {
			t.Errorf("run(%v) returned %d, stdout %q, stderr %q", tc.args, code, out.String(), err.String())
		}
	}
}
