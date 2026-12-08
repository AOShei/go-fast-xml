// Command godoc extracts the text of every file in a list with
// go-fast-xml, as run_doc.py does with a
// Python tool: one process, WORKERS goroutines reading the files in turn,
// the time of each call (Extract and the text rendering, after the bytes
// are read), whether it failed, and the length of the text; the text goes
// to OUTDIR/text/NAME.txt, one line a file to OUTDIR/results.jsonl.
//
//	godoc xml LIST OUTDIR WORKERS
//
// With GODOC_ALL=1 the text is all the library gives as text: the
// metadata's strings (title, authors, subject, keywords, language,
// application, dates, every extra value), then the body with stored data
// and running headers and footers. A profile puts a document's metadata
// (identifiers, dates, publisher, audience) in Document.Metadata, not in
// the body's text.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	gofastxml "github.com/go-fast-docs/go-fast-xml"
)

type result struct {
	File  string  `json:"file"`
	S     float64 `json:"s"`
	Err   *string `json:"err"`
	Chars int     `json:"chars"`
}

type extractor func(context.Context, io.ReaderAt, int64, *gofastcore.Options) (*gofastcore.Document, error)

func main() {
	lib, list, out := os.Args[1], os.Args[2], os.Args[3]
	workers, _ := strconv.Atoi(os.Args[4])
	var extract extractor
	switch lib {
	case "xml":
		extract = (&gofastxml.Extractor{}).Extract
	default:
		panic("unknown library " + lib)
	}
	f, err := os.Open(list)
	if err != nil {
		panic(err)
	}
	var files []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if sc.Text() != "" {
			files = append(files, sc.Text())
		}
	}
	os.MkdirAll(filepath.Join(out, "text"), 0o755)
	all := os.Getenv("GODOC_ALL") == "1"
	res := make([]result, len(files))
	var wg sync.WaitGroup
	for k := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := k; i < len(files); i += workers {
				b, err := os.ReadFile(files[i])
				if err != nil {
					panic(err)
				}
				name := filepath.Base(files[i])
				t0 := time.Now()
				// One worker reads one document at a time (Workers: 1),
				// as the commands do with -j above 1.
				doc, err := extract(context.Background(), bytes.NewReader(b), int64(len(b)), &gofastcore.Options{Workers: 1, Name: name})
				var text string
				if err == nil {
					if all {
						text = allText(doc)
					} else {
						text = doc.Text()
					}
				}
				r := result{File: name, S: time.Since(t0).Seconds(), Chars: len([]rune(text))}
				if err != nil {
					s := fmt.Sprint(err)
					r.Err = &s
				} else {
					os.WriteFile(filepath.Join(out, "text", name+".txt"), []byte(text), 0o644)
				}
				res[i] = r
			}
		}()
	}
	wg.Wait()
	w, _ := os.Create(filepath.Join(out, "results.jsonl"))
	defer w.Close()
	enc := json.NewEncoder(w)
	for _, r := range res {
		enc.Encode(r)
	}
}

// allText is the metadata's strings and the body with stored data and
// furniture (GODOC_ALL).
func allText(doc *gofastcore.Document) string {
	var b strings.Builder
	m := &doc.Metadata
	line := func(s string) {
		if s != "" {
			b.WriteString(s)
			b.WriteByte('\n')
		}
	}
	line(m.Title)
	for _, a := range m.Authors {
		line(a)
	}
	line(m.Subject)
	for _, k := range m.Keywords {
		line(k)
	}
	line(m.Language)
	line(m.Application)
	if !m.Created.IsZero() {
		line(m.Created.Format("2006-01-02"))
	}
	if !m.Modified.IsZero() {
		line(m.Modified.Format("2006-01-02"))
	}
	keys := make([]string, 0, len(m.Extra))
	for k := range m.Extra {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		line(m.Extra[k])
	}
	doc.WriteText(&b, &gofastcore.RenderOptions{Stored: true, Furniture: true})
	return b.String()
}
