package gofastxml

import (
	"context"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-xml/internal/generic"
)

// TestProfileBlockRoom: a document a profile reads is given the first
// room for blocks profiles are sized for; one read generically keeps the
// generic room.
func TestProfileBlockRoom(t *testing.T) {
	pad := strings.Repeat("\n", 8000)
	for _, c := range []struct {
		name, src, profile string
		room               func(int64) int
	}{
		{"profile", `<?xml version="1.0"?>` + pad + `<rss version="2.0"><channel><title>T</title><item><title>A</title><description>B</description></item></channel></rss>`, "feed", generic.ProfileBlocksHint},
		{"generic", `<?xml version="1.0"?>` + pad + `<notes><note>A</note><note>B</note></notes>`, "", generic.BlocksHint},
	} {
		doc, err := new(Extractor).Extract(context.Background(), strings.NewReader(c.src), int64(len(c.src)), &gofastcore.Options{Name: "x.xml"})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := doc.Metadata.Extra[ExtraProfile]; got != c.profile {
			t.Fatalf("%s: profile %q, want %q", c.name, got, c.profile)
		}
		blocks := doc.Parts[0].Blocks
		if want := c.room(int64(len(c.src))); len(blocks) == 0 || len(blocks) > want || cap(blocks) != want {
			t.Errorf("%s: %d blocks in room for %d, want room for %d", c.name, len(blocks), cap(blocks), want)
		}
	}
	if generic.ProfileBlocksHint(1<<30) != generic.MaxBlocksHint {
		t.Error("the profile room is not bounded")
	}
}
