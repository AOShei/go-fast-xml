package generic

import (
	"bytes"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"github.com/AOShei/go-fast-core/blocktext"
	"github.com/AOShei/go-fast-core/clean"
)

// Builder makes the text of one block from pieces with core's builder
// (blocktext), which applies the text conventions as it goes: XML white
// space collapsed to one space (or kept as written under
// xml:space="preserve"), white space trimmed at the ends, control
// characters other than tab and line feed removed (counted in Removed),
// ligatures written as their letters. What is appended is valid UTF-8:
// the scanner hands out text, attribute values and names with U+FFFD for
// each byte that is no character, and counts them.
//
// Len (the builder's) counts the white space held back; len(Text()) is
// the text written. Positions are held in Text(), as the builder says.
type Builder struct {
	blocktext.Builder
	started bool // anything was appended since Reset
	lead    bool // white space came before the first character
}

// Mode is the builder's white space mode for a piece of XML text.
func Mode(preserve bool) blocktext.Mode {
	if preserve {
		return blocktext.Keep
	}
	return blocktext.Collapse
}

// Reset empties the builder, keeping its count and buffers.
func (b *Builder) Reset() {
	b.Builder.Reset()
	b.started, b.lead = false, false
}

// Lead and Trail report that the text appended began or ended with white
// space, which trimming removed: white space held back, or a no-break
// space, which the builder writes as text.
func (b *Builder) Lead() bool { return b.lead }
func (b *Builder) Trail() bool {
	t := b.Text()
	if b.Len() > len(t) {
		return true
	}
	if n := len(t); n > 0 && t[n-1] >= utf8.RuneSelf {
		r, _ := utf8.DecodeLastRune(t)
		return unicode.IsSpace(r)
	}
	return false
}

// Space appends a boundary of white space, as one collapsed space.
func (b *Builder) Space() {
	b.white()
	b.Builder.Space()
}

// LineBreak appends a line break written in the markup: white space held
// before it is dropped and a "\n" is added, so that two breaks give two.
func (b *Builder) LineBreak() {
	b.white()
	b.Builder.LineBreak()
}

// Break appends a hard line break: the white space held before it becomes
// one "\n".
func (b *Builder) Break() {
	b.white()
	b.Builder.Break()
}

func (b *Builder) white() {
	if !b.started {
		b.started, b.lead = true, true
	}
}

// Append appends t. Under preserve, XML white space is kept as written.
func (b *Builder) Append(t []byte, preserve bool) {
	if !b.started {
		b.begin(t)
	}
	b.Flags = clean.Ligatures
	b.Builder.Append(t, Mode(preserve))
}

// begin notes whether t, the first text appended, starts with white space;
// control characters, which are removed, are passed over.
func (b *Builder) begin(t []byte) {
	for i := 0; i < len(t); {
		r, n := utf8.DecodeRune(t[i:])
		i += n
		if r < 0x20 && !unicode.IsSpace(r) || r >= 0x7F && r < 0xA0 && r != 0x85 {
			continue
		}
		b.started, b.lead = true, unicode.IsSpace(r)
		return
	}
}

// String returns the text written, trimmed: the text Finish would give,
// without ending the block.
func (b *Builder) String() string {
	return string(bytes.TrimFunc(b.Text(), unicode.IsSpace))
}

// Split takes the first piece of a text longer than limit, cut at white
// space where there is some in the last half of the piece, else at a
// character boundary, and keeps the rest.
func (b *Builder) Split(limit int) string {
	text, _, _, _ := b.Cut(b.CutPoint(limit))
	return text
}

// WordCut returns where to Cut the text so that the word starting at pos
// is kept whole for what continues it, or -1: pos is where the caller
// knows a word to start in Text() (its source offset is known), and the
// cut is at the text's last white space when that is just before pos and
// no white space is held after the word. The text before the cut must
// have some.
func (b *Builder) WordCut(pos int) int {
	t := b.Text()
	if b.Trail() || pos <= 1 || pos > len(t) {
		return -1
	}
	i := bytes.LastIndexAny(t, " \n\t")
	if i != pos-1 || len(bytes.TrimRightFunc(t[:i], unicode.IsSpace)) == 0 {
		return -1
	}
	return i
}

// SplitWord takes the text up to its last white space as a piece and
// keeps the word after it, which what comes next continues: a text cut
// where a token starts is not cut inside a word. pos is as in WordCut; a
// text WordCut finds no cut in is taken whole (kept is false).
func (b *Builder) SplitWord(pos int) (piece string, kept bool) {
	if at := b.WordCut(pos); at >= 0 {
		piece, _, _, _ = b.Cut(at)
		return piece, true
	}
	piece = b.String()
	b.Reset()
	return piece, false
}

// Clean returns s with the text conventions applied, white space
// collapsed and trimmed, and the counts of what was removed.
// When nothing changes, s itself is returned.
func Clean(s string, preserve bool, b *Builder) string {
	b.Reset()
	// Append only reads its argument: s is read in place, not copied.
	b.Append(unsafe.Slice(unsafe.StringData(s), len(s)), preserve)
	if t := b.Text(); string(t) == s && !edgeSpace(t) {
		return s
	}
	return b.String()
}

// edgeSpace reports whether t starts or ends with white space that is not
// XML's (a no-break space), which the builder writes and trimming takes.
func edgeSpace(t []byte) bool {
	if len(t) == 0 || t[0] < utf8.RuneSelf && t[len(t)-1] < utf8.RuneSelf {
		return false
	}
	first, _ := utf8.DecodeRune(t)
	last, _ := utf8.DecodeLastRune(t)
	return unicode.IsSpace(first) || unicode.IsSpace(last)
}

// CleanName returns s, a name or identifier, valid UTF-8 and with no
// control characters; nothing else is changed. The scanner hands out
// names and values as valid UTF-8, so s is valid.
func CleanName(s string, b *Builder) string {
	clean := true
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c == 0x7F || c >= 0x80 {
			clean = false
			break
		}
	}
	if clean {
		return s
	}
	out := make([]byte, 0, len(s))
	for _, r := range s {
		switch {
		case r < 0x20 || r >= 0x7F && r < 0xA0:
			b.Removed++
		default:
			out = utf8.AppendRune(out, r)
		}
	}
	return string(out)
}
