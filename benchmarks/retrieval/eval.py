"""Retrieval quality: RepoWiki's BM25F search against local embedding models.

Runs every query in queries.json against
  - bm25:   the real `repowiki search --json` of the binary under test,
  - bm25:translated: the same, with the English query an agent following the
            skill would issue for a non-English question ("translation"),
  - embed:  cosine similarity over section chunks (an entry scores as its best
            chunk) for each sentence-transformers model below,
  - hybrid: reciprocal rank fusion of bm25 and one embedding model,
and reports hit@1, recall@3, recall@5 and MRR per method and query category.
Usage (needs Python with sentence-transformers and PyYAML; downloads the
models on first use):

    python benchmarks/retrieval/eval.py --repowiki /path/to/repowiki --project .

Results are written to benchmarks/retrieval/results.json. The numbers and the
decision they support are in docs/BENCHMARKS.md.
"""

import argparse
import json
import os
import subprocess
import sys
import time
from collections import defaultdict

import numpy as np
import yaml

MODELS = {
    # name: (query prefix, passage prefix)
    "BAAI/bge-small-en-v1.5": ("Represent this sentence for searching relevant passages: ", ""),
    "sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2": ("", ""),
    "intfloat/multilingual-e5-small": ("query: ", "passage: "),
}
RRF_K = 60


def load_entries(project):
    root = os.path.join(project, ".rwiki", "knowledge")
    entries = []
    for dirpath, _, files in os.walk(root):
        for f in sorted(files):
            if not f.endswith(".md"):
                continue
            text = open(os.path.join(dirpath, f), encoding="utf-8").read()
            _, header, body = text.split("---\n", 2)
            h = yaml.safe_load(header)
            entries.append({"id": h["id"], "title": h["title"], "summary": h["summary"],
                            "tags": h.get("tags") or [], "body": body})
    return sorted(entries, key=lambda e: e["id"])


def chunks(e):
    """Title+summary+tags, then one chunk per '## ' section of the body."""
    head = f'{e["title"]}. {e["summary"]} {" ".join(e["tags"])}'
    out, cur = [head], []
    for line in e["body"].splitlines():
        if line.startswith("## ") and cur:
            out.append(e["title"] + ": " + "\n".join(cur))
            cur = []
        cur.append(line)
    if cur:
        out.append(e["title"] + ": " + "\n".join(cur))
    return out


def bm25(binary, project, query, n):
    env = dict(os.environ, RWIKI_HOME=os.environ.get("RWIKI_HOME", "/tmp/rwh/eval-home"))
    out = subprocess.run([binary, "-C", project, "search", "--json", "--limit", str(n), "--budget", "-1", query],
                         capture_output=True, text=True, env=env, check=True).stdout
    return [h["id"] for h in json.loads(out)["hits"]]


def rrf(*rankings):
    score = defaultdict(float)
    for r in rankings:
        for i, d in enumerate(r):
            score[d] += 1.0 / (RRF_K + i + 1)
    return [d for d, _ in sorted(score.items(), key=lambda kv: -kv[1])]


def metrics(ranked, relevant):
    rel = set(relevant)
    first = next((i for i, d in enumerate(ranked) if d in rel), None)
    return {
        "hit@1": 1.0 if ranked[:1] and ranked[0] in rel else 0.0,
        "recall@3": len(rel & set(ranked[:3])) / len(rel),
        "recall@5": len(rel & set(ranked[:5])) / len(rel),
        "mrr": 0.0 if first is None else 1.0 / (first + 1),
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--rwiki", "--repowiki", dest="rwiki", required=True)
    ap.add_argument("--project", default=".")
    ap.add_argument("--queries", default=os.path.join(os.path.dirname(__file__), "queries.json"))
    ap.add_argument("--out", default=os.path.join(os.path.dirname(__file__), "results.json"))
    args = ap.parse_args()

    from sentence_transformers import SentenceTransformer

    entries = load_entries(args.project)
    ids = [e["id"] for e in entries]
    queries = json.load(open(args.queries, encoding="utf-8"))
    missing = {r for q in queries for r in q["relevant"]} - set(ids)
    if missing:
        sys.exit(f"queries name entries that do not exist: {sorted(missing)}")

    runs = {}
    t = time.time()
    runs["bm25"] = [bm25(args.rwiki, args.project, q["query"], len(ids)) for q in queries]
    cost = {"bm25": {"query_ms": round((time.time() - t) / len(queries) * 1000, 1), "note": "per CLI process, incl. start-up"}}
    runs["bm25:translated"] = [bm25(args.rwiki, args.project, q["translation"], len(ids)) if "translation" in q else r
                               for q, r in zip(queries, runs["bm25"])]

    chunk_owner, chunk_text = [], []
    for i, e in enumerate(entries):
        for c in chunks(e):
            chunk_owner.append(i)
            chunk_text.append(c)
    owner = np.array(chunk_owner)
    for name, (qp, pp) in MODELS.items():
        model = SentenceTransformer(name, device="cpu")
        t = time.time()
        cv = model.encode([pp + c for c in chunk_text], normalize_embeddings=True, batch_size=32)
        index_s = time.time() - t
        t = time.time()
        qv = model.encode([qp + q["query"] for q in queries], normalize_embeddings=True)
        query_ms = (time.time() - t) / len(queries) * 1000
        ranked = []
        for v in qv:
            sim = cv @ v
            best = np.full(len(entries), -1.0)
            np.maximum.at(best, owner, sim)
            ranked.append([ids[i] for i in np.argsort(-best)])
        short = name.split("/")[-1]
        runs[short] = ranked
        runs["hybrid:" + short] = [rrf(b, r) for b, r in zip(runs["bm25"], ranked)]
        cost[short] = {"chunks": len(chunk_text), "index_s": round(index_s, 2), "query_ms": round(query_ms, 1),
                       "max_seq_length": model.max_seq_length}

    table = {}
    for method, ranked in runs.items():
        per = defaultdict(lambda: defaultdict(list))
        for q, r in zip(queries, ranked):
            for k, v in metrics(r, q["relevant"]).items():
                per["all"][k].append(v)
                per[q["category"]][k].append(v)
        table[method] = {cat: {k: round(float(np.mean(v)), 3) for k, v in m.items()} for cat, m in per.items()}

    misses = {m: [q["query"] for q, r in zip(queries, ranked) if not set(r[:5]) & set(q["relevant"])]
              for m, ranked in runs.items()}
    json.dump({"entries": len(entries), "queries": len(queries), "metrics": table, "cost": cost, "misses@5": misses},
              open(args.out, "w"), indent=1, ensure_ascii=False)

    cats = ["all"] + sorted({q["category"] for q in queries})
    print(f"{len(entries)} entries, {len(queries)} queries")
    print("| method | " + " | ".join(f"{c} hit@1 / R@5 / MRR" for c in cats) + " |")
    print("|---|" + "---|" * len(cats))
    for method, m in table.items():
        cells = [f'{m[c]["hit@1"]:.2f} / {m[c]["recall@5"]:.2f} / {m[c]["mrr"]:.2f}' for c in cats]
        print(f"| {method} | " + " | ".join(cells) + " |")
    print(json.dumps(cost, indent=1))


if __name__ == "__main__":
    main()
