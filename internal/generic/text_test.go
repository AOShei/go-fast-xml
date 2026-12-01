package generic

import (
	"testing"
)

// Characters written by their numbers, to keep them visible in the source.
var (
	nbsp = string(rune(0xA0))
	nel  = string(rune(0x85))
	c1   = string(rune(0x90))
	ffi  = string(rune(0xFB03))
	repl = string(rune(0xFFFD))
	eAc  = string(rune(0xE9))
)

func TestBuilder(t *testing.T) {
	for _, c := range []struct {
		in       []string
		preserve bool
		want     string
		lead     bool
		trail    bool
	}{
		{[]string{"  a \n\t b  ", " c "}, false, "a b c", true, true},
		{[]string{nbsp + "x" + nbsp + " y" + nbsp}, false, "x" + nbsp + " y", true, true},
		{[]string{"\n  line 1\n\tline 2  \n"}, true, "line 1\n\tline 2", true, true},
		{[]string{"a\x00b\x1bc" + nel + "d" + c1 + "e"}, false, "abc de", false, false},
		{[]string{ffi + "x", repl + "y"}, false, "ffix" + repl + "y", false, false},
	} {
		var b Builder
		for _, s := range c.in {
			b.Append([]byte(s), c.preserve)
		}
		if got := b.String(); got != c.want || b.Lead() != c.lead || b.Trail() != c.trail {
			t.Errorf("%q: %q lead %v trail %v", c.in, got, b.Lead(), b.Trail())
		}
	}
}

// CleanName removes control characters and keeps a U+FFFD.
func TestCleanName(t *testing.T) {
	var b Builder
	if got := CleanName("a"+repl+"b\x01"+c1+eAc, &b); got != "a"+repl+"b"+eAc || b.Removed != 2 {
		t.Errorf("%q removed %d", got, b.Removed)
	}
}
