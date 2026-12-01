package gofastxml

import (
	"context"
	"strings"
	"testing"

	"github.com/AOShei/go-fast-core"
	"github.com/AOShei/go-fast-xml/internal/generic"
)

// notesWarning returns the limit.exceeded message about the notes left
// out past the bound on the notes waiting for a block, or "".
func notesWarning(doc *gofastcore.Document) string {
	for _, w := range doc.AllWarnings() {
		if w.Code == gofastcore.WarnLimitExceeded && w.Severity == gofastcore.SeverityError && strings.Contains(w.Message, "waited for the block they stand in") {
			return w.Message
		}
	}
	return ""
}

// One bound, one behaviour: past MaxPendingBlocks notes waiting for a
// block, generic reading and the engine leave the further notes out and
// say so with limit.exceeded; the block's text is never cut. Blocks that
// wait for an element not yet known to be a block are bounded only by
// the text budget: the element, once it has text, is one block.
func TestPendingCutGeneric(t *testing.T) {
	n := generic.MaxPendingBlocks + 100
	check := func(name string, doc *gofastcore.Document, wantNotes int, cut bool) {
		t.Helper()
		if err := doc.Validate(); err != nil {
			t.Fatal(err)
		}
		if got := notesWarning(doc) != ""; got != cut {
			t.Errorf("%s: limit.exceeded for notes %v, want %v", name, got, cut)
		}
		paras, notes, words := 0, 0, 0
		for _, p := range doc.Parts {
			for _, b := range p.Blocks {
				if b.Continued {
					t.Errorf("%s: a Continued block", name)
				}
				if b.Kind == gofastcore.KindNote {
					notes++
					continue
				}
				paras++
				words += strings.Count(b.Text, "w")
			}
		}
		if paras != 1 || words != n || notes != wantNotes {
			t.Errorf("%s: %d paragraphs, %d words, %d notes; want 1, %d, %d", name, paras, words, notes, n, wantNotes)
		}
	}
	for name, c := range map[string]struct {
		src   string
		notes int
		cut   bool
	}{
		// More attribute notes wait for a paragraph than the bound.
		"notes": {"<r><p>lead " + strings.Repeat(`<x a="v">w </x>`, n) + "end</p></r>", generic.MaxPendingBlocks, true},
		// More comments inside a paragraph than the bound.
		"comments": {"<r><p>lead " + strings.Repeat(`<!--c-->w `, n) + "end</p></r>", generic.MaxPendingBlocks, true},
		// More blocks wait for an element not yet known to be a block,
		// which then has text: it is one block.
		"queue": {"<r><d>" + strings.Repeat(`<p>w</p>`, n) + "tail</d></r>", 0, false},
	} {
		doc, err := ExtractBytes(context.Background(), []byte(c.src), nil)
		if err != nil {
			t.Fatal(err)
		}
		if doc.Metadata.Extra[ExtraProfile] != "" {
			t.Fatalf("%s: read with profile %q", name, doc.Metadata.Extra[ExtraProfile])
		}
		check(name, doc, c.notes, c.cut)
	}
	// Under the bound nothing is said.
	doc, err := ExtractBytes(context.Background(), []byte("<r><p>lead "+strings.Repeat(`<x a="v">w </x>`, 100)+"end</p></r>"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if w := notesWarning(doc); w != "" {
		t.Errorf("under the bound: %s", w)
	}
	// A row span past MaxRowSpan is cut, and limit.exceeded says so.
	prof := head("rs", `{"root": "d"}`) + `"rules": [
		{"match": "T", "as": "table"}, {"match": "R", "as": "row"},
		{"match": "C", "as": "cell", "rowspan": "rs"}]}`
	rs := extractWith(t, prof, `<d><T><R><C rs="100000">a</C><C>b</C></R><R><C>c</C></R></T></d>`, nil)
	found := false
	for _, w := range rs.AllWarnings() {
		found = found || w.Code == gofastcore.WarnLimitExceeded && strings.Contains(w.Message, "spanning more than 65535 rows")
	}
	if !found {
		t.Errorf("row span: no limit.exceeded: %+v", rs.AllWarnings())
	}
	// The engine's bound gives the same message.
	eng := r5Extract(t, r5Prof, "<r><p>lead "+strings.Repeat(`<x a="v">w </x>`, n)+"end</p></r>", nil)
	check("engine", eng, generic.MaxPendingBlocks, true)
}
