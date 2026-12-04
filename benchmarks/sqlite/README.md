# SQLite driver experiment

Evidence for [ADR-0002](../../docs/adr/0002-files-as-the-knowledge-store.md)
and [docs/BENCHMARKS.md](../../docs/BENCHMARKS.md) section 3. Each directory
is a separate Go module, so RepoWiki itself does not depend on any SQLite
driver. `common.go` is identical in all three: it creates an FTS5 table,
inserts 5,000 documents of 400 words and runs 200 two-term BM25 queries.

```bash
cd mattn   && go build -o bin-default . && ./bin-default            # FTS5 missing
cd mattn   && go build -tags sqlite_fts5 -o bin-fts5 . && ./bin-fts5
cd mattn   && CGO_ENABLED=0 go build -o bin-nocgo . && ./bin-nocgo  # runtime stub
cd modernc && go build -o bin-default . && ./bin-default
cd ncruces && go build -o bin-default . && ./bin-default            # FTS5 missing
```
