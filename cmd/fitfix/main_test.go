package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunRejectsBadInput(t *testing.T) {
	for name, args := range map[string][]string{
		"no serial":  {},
		"serial max": {"-serial", "4294967295"},
		"bad offset": {"-serial", "3400000001", "-utc-offset", "999999"},
		"not a FIT":  {"-serial", "3400000001"},
	} {
		var out, log bytes.Buffer
		if err := run(args, strings.NewReader("not a fit file"), &out, &log); err == nil {
			t.Errorf("%s: expected an error", name)
		}
		if out.Len() != 0 {
			t.Errorf("%s: wrote %d bytes despite the error", name, out.Len())
		}
	}
}
