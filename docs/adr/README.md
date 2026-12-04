# Architecture decision records

| ADR | Decision |
|---|---|
| [0001](0001-clean-room-rewrite.md) | Clean-room rewrite instead of refactoring the baseline |
| [0002](0002-files-as-the-knowledge-store.md) | Markdown entry files in the work tree as the knowledge store |
| [0003](0003-in-memory-bm25f-no-embeddings.md) | In-memory BM25F per invocation; no embeddings, no persistent index |
| [0004](0004-content-hash-freshness.md) | Freshness from cited content, not from a git baseline |
| [0005](0005-executors-decoupled-from-the-engine.md) | The engine never runs a model; executors are pluggable |
| [0006](0006-hooks-record-updates-run-elsewhere.md) | Git hooks record changes; updates run outside git operations |
| [0007](0007-pure-go-minimal-dependencies.md) | Pure Go, CGO-free, minimal dependencies |
| [0008](0008-rwiki-cli-and-runtime-namespace.md) | Keep RepoWiki brand; separate CLI and runtime namespace as `rwiki` |
| [0009](0009-unified-executor-profiles.md) | Unified Executor Profiles and honest budget metering |
| [0010](0010-universal-ignore-policy-engine.md) | Universal Ignore Policy Engine |
