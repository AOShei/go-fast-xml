package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCharsetFlag(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.xml")
	// "\xc4\xe0" is "Да" in windows-1251; the file says ISO-8859-1.
	os.WriteFile(a, []byte("<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><doc><p>\xc4\xe0</p></doc>"), 0o644)
	var out, errs bytes.Buffer
	if code := run(context.Background(), []string{"-charset", "windows-1251", "-format", "text", a}, &out, &errs); code != 0 {
		t.Fatalf("exit %d: %s", code, errs.String())
	}
	if got := strings.TrimSpace(out.String()); got != "Да" {
		t.Errorf("text %q", got)
	}
	out.Reset()
	errs.Reset()
	// An unknown label is ignored with a warning, as gofasthtml ignores
	// its own: the file is read as its declaration says.
	if code := run(context.Background(), []string{"-charset", "no-such-encoding", "-format", "text", a}, &out, &errs); code != 0 || strings.TrimSpace(out.String()) != "\u00c4\u00e0" {
		t.Errorf("exit %d, out %q, errors %q", code, out.String(), errs.String())
	}
	out.Reset()
	if code := run(context.Background(), []string{"-charset", "no-such-encoding", a}, &out, &errs); code != 0 || !strings.Contains(out.String(), "xml.charset_unsupported") {
		t.Errorf("JSON: exit %d, out %q", code, out.String())
	}
}
