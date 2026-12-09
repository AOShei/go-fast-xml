package gofastxml

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// What breaks a rule of XML the scanner reads past, kept as written, is
// said in the document's one input.repaired warning, in core's words
// (xmlscan's Malformed.Message), after the places read leniently; what
// those count already (a "&" that starts no reference, text or an element
// outside the root element, a late document type declaration) is not
// said twice.
func TestMalformedXMLIsSaid(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"both", `<doc><p a="1"b="2">x</p><p>y & z</p><!-- c -- d --></doc>`,
			`1 place where the markup is not well formed read leniently (mismatched or unclosed tags, a stray < or &, attributes without quotes or values, references to an entity inside its own replacement); ` +
				`2 places break the rules of XML, read as written: 1 attribute with no white space before it, 1 comment holding "--"`},
		{"read past only", `<!doctype doc><doc><p>x</p><?XML version="1.0"?></doc>`,
			`2 places break the rules of XML, read as written: 1 XML declaration ("<?xml") not at the start, ` +
				`1 document type declaration out of place or not written "<!DOCTYPE"`},
		{"said once", `<doc>x</doc><doc2/>tail<!DOCTYPE a>`,
			`3 places where the markup is not well formed read leniently (mismatched or unclosed tags, a stray < or &, attributes without quotes or values, references to an entity inside its own replacement)`},
		{"well-formed", `<?xml version="1.0"?><!DOCTYPE doc><doc a="1" b="2"><p>y &amp; z</p><!-- c - d --></doc>`, ``},
	} {
		doc := extract(t, c.src, nil)
		var got []string
		for _, w := range doc.AllWarnings() {
			if w.Code == gofastcore.WarnInputRepaired {
				got = append(got, w.Message)
				if w.Severity != gofastcore.SeverityWarning {
					t.Errorf("%s: severity %v", c.name, w.Severity)
				}
			}
		}
		if c.want == "" && len(got) != 0 || c.want != "" && (len(got) != 1 || got[0] != c.want) {
			t.Errorf("%s: input.repaired %q\nwant %q", c.name, got, c.want)
		}
	}
	if got := lines(extract(t, `<doc><p a="1"b="2">x &amp; y</p></doc>`, nil)); !strings.Contains(got, `"x & y"`) {
		t.Errorf("read as written: %s", got)
	}
}
