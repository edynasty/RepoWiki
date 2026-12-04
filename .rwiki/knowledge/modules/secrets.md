---
schema: 1
id: modules/secrets
kind: module
title: internal/secrets — credential detection for entries and prompts
summary: Scans text for token-shaped credentials (private keys, cloud and forge tokens, JWTs, URL credentials, assigned secrets) with an entropy gate and redacted findings. Entry validation rejects anything it flags. Read it before adding a rule, loosening the entropy filter or relying on it for anything other than a safety net.
tags:
  - security
  - secrets
  - validation
  - entropy
  - credentials
scope:
  - internal/secrets/**
sources:
  - path: internal/secrets/secrets.go
    lines: 1-5
    hash: 2412c2a84c2775dc
    anchor: 89a0c2d26eb5de27
  - path: internal/secrets/secrets.go
    lines: 21-26
    hash: 2412c2a84c2775dc
    anchor: a395d32ef7f8ad4e
  - path: internal/secrets/secrets.go
    lines: 28-45
    hash: 2412c2a84c2775dc
    anchor: 33db44d822cfdcce
  - path: internal/secrets/secrets.go
    lines: 38-44
    hash: 2412c2a84c2775dc
    anchor: 9103c658f25fac73
  - path: internal/secrets/secrets.go
    lines: 47-66
    hash: 2412c2a84c2775dc
    anchor: d1825d0b0647f827
  - path: internal/secrets/secrets.go
    lines: 53-61
    hash: 2412c2a84c2775dc
    anchor: a14acfd44144a170
  - path: internal/secrets/secrets.go
    lines: 104-109
    hash: 2412c2a84c2775dc
    anchor: aca508b2f44b5a5d
  - path: internal/secrets/secrets.go
    lines: 13-19
    hash: 2412c2a84c2775dc
    anchor: f67fce075cf5c136
  - path: internal/secrets/secrets.go
    lines: 68-87
    hash: 2412c2a84c2775dc
    anchor: 61cfe5b6492088ee
  - path: internal/secrets/secrets.go
    lines: 89-102
    hash: 2412c2a84c2775dc
    anchor: 02cf3fb9763fcd64
  - path: internal/knowledge/validate.go
    lines: 200-239
    hash: b1578991a8234719
    anchor: 905e4e84b0f5b717
  - path: internal/secrets/secrets_test.go
    lines: 8-10
    hash: 27c8245328962843
    anchor: 6e9c6f6412f6b95f
related:
  - modules/knowledge
basis: source
managed: true
origin:
  by: agent:omp-RefreshCore
  commit: 2d266770b5059184acfdbbfee15ea29daa430aab
  at: "2026-12-01T12:59:16Z"
scope_state:
  files: 2
  hash: 9aa442f59c7454c6
---

## Responsibility

`internal/secrets` finds credentials in text so they never enter a knowledge
entry or leave the machine in a prompt. The package comment states detection
is deliberately simple and biased towards flagging: a false positive costs a
rewrite, a false negative can leak a key (`internal/secrets/secrets.go:1-5`).
It is a detector only — it does not read files, call a network or redact the
source text.

## Rules

A rule pairs a name with a compiled regular expression, optionally a capture
group that holds the secret value and an `entropy` flag requiring a
high-entropy value (`internal/secrets/secrets.go:21-26`). The built-in rules
cover private-key headers, AWS access key ids, GitHub, GitLab and Slack
tokens, OpenAI-style `sk-` keys, Google API keys, Stripe live keys, JWTs, URL
credentials and key/value assignments such as `api_key = "..."` or
`password: ...` (`internal/secrets/secrets.go:28-45`). The URL-credential and
assigned-secret rules extract capture group 1 and require entropy, which is
what keeps placeholders like `your-password-here` from being reported
(`internal/secrets/secrets.go:38-44`).

## Scanning and reporting

`Scan` splits the input into lines and applies every rule to each line, so
findings carry a 1-based line number (`internal/secrets/secrets.go:47-66`).
The reported value is either the whole match or the configured capture group,
and it is redacted to the first four characters followed by eight asterisks
(`internal/secrets/secrets.go:53-61`, `internal/secrets/secrets.go:104-109`).
Findings are plain data (`Rule`, `Line`, `Redacted`) so callers can format
them (`internal/secrets/secrets.go:13-19`).

The entropy gate requires at least 12 characters, at least one letter and one
digit, and Shannon entropy of at least 3.3 bits per character
(`internal/secrets/secrets.go:68-87`, `internal/secrets/secrets.go:89-102`).
Rules without the entropy flag fire on the pattern alone.

## Where it is used

Entry validation joins every field a submitter controls — id, kind, title,
summary, body, tags, scope, related, source paths, URLs and notes, and origin
— into `secretText`, one value per line, and scans it. Every finding becomes
a `secret_detected` error on field `entry` that names the rule and the redacted
value (`internal/knowledge/validate.go:200-239`). That is the only
enforcement point in this package's callers: a submission containing a
token-shaped string is rejected before publication, whether the string sits in
the body, a header value or a source note. RepoWiki-written fields (hashes,
anchors, scope_state) are not scanned because they are computed from file
contents.

## Pitfalls and change checklist

- Detection is line-scoped, so a credential split across lines or assembled by
  string concatenation is not found.
- The entropy gate trades recall for precision: short, low-entropy or
  digit-free secrets under the `assigned-secret` and URL rules are not
  reported. Do not treat a clean scan as proof that a document is safe.
- Long random identifiers (hashes, build ids) that mix letters and digits can
  trip the entropy-gated rules; the finding is a rewrite prompt, not a
  vulnerability report.
- Scanning every controlled field means a credential in a tag, scope glob,
  related id or source note rejects the entry, not only body prose; a new
  header field must be added to `secretText` too.
- Adding a rule means adding a case built by concatenation in the tests, so the
  test file itself never contains a literal credential pattern
  (`internal/secrets/secrets_test.go:8-10`).
- Rule order is not significance: every rule is applied and all findings are
  returned.
