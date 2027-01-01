package main

import (
	"strings"
	"testing"
)

func TestDisplayServiceArguments(t *testing.T) {
	for _, n := range []int{1, 479, 480, 481, 960, 1024, 1025, 15999, 16000} {
		s := strings.Repeat("a", n-1) + "Z"
		parts := splitDisplayArgs(s)
		for _, part := range parts {
			if len(part) == 0 || len(part) > 480 {
				t.Fatal(n, len(part))
			}
		}
		if got, ok := joinDisplayArgs(parts); !ok || got != s {
			t.Fatal(n)
		}
	}
	long := strings.Repeat("x", 16001)
	if len(splitDisplayArgs(long)) != 0 || len(splitDisplayArgs("")) != 0 {
		t.Fatal("invalid outgoing length")
	}
	old := strings.Repeat("a", 900)
	if got, ok := joinDisplayArgs([]string{old}); !ok || got != old {
		t.Fatal("legacy request")
	}
	for _, parts := range [][]string{nil, {""}, {long}, {"a", "b"}, {strings.Repeat("b", 480), ""}, make([]string, 35), append(splitDisplayArgs(long[:15840]), long[15840:])} {
		if _, ok := joinDisplayArgs(parts); ok {
			t.Fatal("invalid service arguments")
		}
	}
}
