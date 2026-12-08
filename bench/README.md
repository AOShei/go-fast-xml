# Benchmark

go-fast-xml against the tools in use today for the text of XML files: lxml, Python's `xml.etree.ElementTree`, BeautifulSoup with lxml's XML parser, Kreuzberg and MarkItDown. The results are in [`comparison.md`](comparison.md) (written by `report_xml.py`; do not edit).

- **Input:** the development half of the shared corpus's XML (24 kinds of document, `.testdata/corpus/dev/xml-*`), linked into one folder as `KIND--NAME` so that names do not collide. The held-out half is not used.
- **Speed:** each tool reads every file in one long-lived process, with one worker and with 24 (`run_all_doc.sh`, `run_doc.py`, `godoc`); the time of a file is the call alone, after its bytes are read. `measure.py` gives wall time, CPU time and peak memory of the process tree, waiting for the machine to be quiet and repeating a run that other processes disturbed.
- **Accuracy:** against the text of the elements of 300 files chosen at random, as lxml reads them (`reference_xml.py`), by words (`score_text.py`). Recall, the share of a file's text a tool keeps, is what this measures well; lxml's own text scores 1 by construction.

## What the comparison shows

On 9,335 XML files (348 MB, 24 kinds of document). Every tool measured again on 2026-12-05, go-fast-xml at v0.13.1 on go-fast-core v0.4.6 (v0.14.0 changes only `Attrs` keys, not text). `godoc` now builds v0.16.0, the first release at github.com/go-fast-docs. The figures, those of v0.13.1:

- **Speed.** With one worker, go-fast-xml reads them in 4.0 s; lxml and ElementTree, which only gather the text of the elements, take 2.8 and 3.0 s. Kreuzberg is 3.9 times slower, BeautifulSoup 8.9 times and MarkItDown 15.3 times. With 24 workers: go-fast-xml 0.77 s, ElementTree 0.51 s, lxml 0.58 s, Kreuzberg 2.3 s.
  - go-fast-xml does more per file: for the 26 kinds it has profiles for, it gives headings, lists, tables, notes and metadata, each block with its bytes in the file, and hands embedded HTML and attachments to other readers.
- **Memory.** With 24 workers go-fast-xml peaks at 474 MB; ElementTree 856 MB, lxml 1.4 GB, Kreuzberg 2.0 GB, MarkItDown 4.9 GB.
- **Failures.** go-fast-xml failed on 1 file; lxml on 8 and ElementTree on 13 (files they cannot parse), MarkItDown on 1.
- **Accuracy.** Everything go-fast-xml gives as text keeps 99.4% of the elements' words (0.994 recall; lxml's own text is the reference). Its `Text()` alone keeps 83.3%: a profile puts a document's metadata (identifiers, dates, publisher, audience) in `Document.Metadata`, not in the body. Of the rest, a feed item's link and date are attributes of its block. Service Public's box labels ("À savoir", "Attention"), a paragraph's `Marker`, are in the text since core v0.4.3 (0.992 and 0.831 before).
- **`GOGC`.** 200 gives 3.7 s and 0.69 s (peak 605 MB at 24 workers, against 492 MB); the library keeps Go's default.

`measure.py`, `run_all_doc.sh` and `score_text.py` are those of go-fast-odf's benchmark; `godoc` is a module of its own, so it is not part of the library's build.

## Reproducing

The Python tools are those of the text environment (`bench-env/.venv-text`, from `requirements-text.txt` of go-fast-odf's benchmark). With `DATA` a directory outside the repository:

```sh
# The files: the shared corpus's development XML, linked as KIND--NAME.
mkdir -p $DATA/files
for d in ../.testdata/corpus/dev/xml-*; do
  for f in $d/*; do ln -s "$(realpath $f)" "$DATA/files/$(basename $d | cut -c5-)--$(basename $f)"; done
done
ls $DATA/files/* > $DATA/xml.list

# The tools.
(cd bench/godoc && go build -o godoc .)
BENCH_ENV=../bench-env bench/run_all_doc.sh xml $DATA/xml.list $DATA/results-xml \
  go-fast lxml etree bs4-xml kreuzberg markitdown > $DATA/run.log
for g in 100 200 400; do for w in 1 24; do
  GOGC=$g python -I bench/measure.py $DATA/gogc/xml/gogc$g-$w/measure.json -- \
    bench/godoc/godoc xml $DATA/xml.list $DATA/gogc/xml/gogc$g-$w $w
done; done

# Accuracy, and the report.
python -I bench/reference_xml.py $DATA/xml.list $DATA/reference-xml 300
GODOC_ALL=1 bench/godoc/godoc xml $DATA/xml.list $DATA/results-xml/go-fast-all-1 1
python -I bench/score_text.py $DATA/reference-xml $DATA/results-xml/*-1 > $DATA/scores-xml.json
python -I bench/report_xml.py $DATA $DATA/gogc > bench/comparison.md
```
