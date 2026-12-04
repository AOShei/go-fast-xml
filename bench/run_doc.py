"""Extract the text of every file in a list with one Python tool, for the
XML comparison.

    python -I run_doc.py TOOL LIST OUTDIR WORKERS

Each worker process imports the tool once and reads its share of the
files (in order, interleaved). For each file: the seconds the call took
(time.perf_counter, after the bytes are read), whether it raised (and the
exception's type), and the length of the text. The text is written to
OUTDIR/text/NAME.txt. A call longer than 60 s is stopped and counted as a
timeout. OUTDIR/results.jsonl gets one line a file.

The tools:
- lxml: the text of every element and every tail (itertext), a line each;
  external entities are not resolved and the network is not used;
- etree: the same with Python's xml.etree.ElementTree;
- bs4-xml: BeautifulSoup with lxml's XML parser, get_text, a line a string;
- kreuzberg: extract_bytes_sync, as application/xml;
- markitdown: MarkItDown.convert_stream, as .xml.
"""
import io, json, os, signal, sys, time
from multiprocessing import Pool

TOOL, LIST, OUT, WORKERS = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4])


def make(tool):
    if tool == "lxml":
        from lxml import etree
        parser = etree.XMLParser(resolve_entities=False, no_network=True, huge_tree=True)
        def f(b):
            root = etree.fromstring(b, parser)
            return "\n".join(t for t in root.itertext() if t.strip())
        return f
    if tool == "etree":
        import xml.etree.ElementTree as ET
        def f(b):
            root = ET.fromstring(b)
            return "\n".join(t for t in root.itertext() if t.strip())
        return f
    if tool == "bs4-xml":
        from bs4 import BeautifulSoup
        return lambda b: BeautifulSoup(b, "lxml-xml").get_text("\n", strip=True)
    if tool == "kreuzberg":
        from kreuzberg import extract_bytes_sync
        return lambda b: extract_bytes_sync(b, mime_type="application/xml").content
    if tool == "markitdown":
        # markitdown detects file types with magika, an onnxruntime model
        # whose session starts a thread per core in every process; held to
        # one thread here, as every other tool's worker is (as in
        # go-fast-ooxml's bench/batch/run_py.py).
        import onnxruntime as rt
        session = rt.InferenceSession
        def one_thread(*a, **k):
            so = k.get("sess_options") or rt.SessionOptions()
            so.intra_op_num_threads = so.inter_op_num_threads = 1
            k["sess_options"] = so
            return session(*a, **k)
        rt.InferenceSession = one_thread
        from markitdown import MarkItDown, StreamInfo
        md = MarkItDown()
        return lambda b: md.convert_stream(io.BytesIO(b), stream_info=StreamInfo(extension=".xml")).text_content
    raise SystemExit("unknown tool " + tool)


class Timeout(Exception):
    pass


def alarm(*_):
    raise Timeout()


def work(args):
    k, files = args
    signal.signal(signal.SIGALRM, alarm)
    f = make(TOOL)
    out = []
    for path in files:
        name = os.path.basename(path)
        b = open(path, "rb").read()
        t0 = time.perf_counter()
        err, n = None, 0
        signal.alarm(60)
        try:
            text = f(b) or ""
            n = len(text)
        except Timeout:
            err = "Timeout"
        except BaseException as e:  # a tool's failure, whatever it is
            err = type(e).__name__
        finally:
            signal.alarm(0)
        dt = time.perf_counter() - t0
        if err is None:
            with open(os.path.join(OUT, "text", name + ".txt"), "w", encoding="utf-8", errors="replace") as o:
                o.write(text)
        out.append({"file": name, "s": dt, "err": err, "chars": n})
    return out


def main():
    files = [l.strip() for l in open(LIST) if l.strip()]
    os.makedirs(os.path.join(OUT, "text"), exist_ok=True)
    shares = [(k, files[k::WORKERS]) for k in range(WORKERS)]
    if WORKERS == 1:
        res = [work(shares[0])]
    else:
        with Pool(WORKERS) as p:
            res = p.map(work, shares)
    with open(os.path.join(OUT, "results.jsonl"), "w") as o:
        for part in res:
            for r in part:
                o.write(json.dumps(r) + "\n")


if __name__ == "__main__":
    main()
