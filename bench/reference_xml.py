"""Write the reference text of a random sample of the files: the text of
every element and every tail as lxml reads it (itertext), a line each.

    python -I reference_xml.py LIST REFDIR N

N files are drawn with a fixed seed; a file lxml cannot parse is left
out. This is all the text the file's elements hold, which is what a tool
can keep or lose: a reader that gives more (attribute values, structure
notes) loses precision against it, not recall.
"""
import os, random, sys
from lxml import etree

LIST, REF, N = sys.argv[1], sys.argv[2], int(sys.argv[3])
files = sorted(l.strip() for l in open(LIST) if l.strip())
random.Random(1).shuffle(files)
os.makedirs(REF, exist_ok=True)
parser = etree.XMLParser(resolve_entities=False, no_network=True, huge_tree=True)
n = 0
for path in files:
    if n == N:
        break
    try:
        root = etree.fromstring(open(path, "rb").read(), parser)
    except Exception:
        continue
    with open(os.path.join(REF, os.path.basename(path) + ".txt"), "w", encoding="utf-8") as o:
        o.write("\n".join(t for t in root.itertext() if t.strip()))
    n += 1
print(n, "references")
