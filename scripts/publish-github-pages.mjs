#!/usr/bin/env node
/**
 * RepoWiki -> GitHub Pages Zero-Click Publisher
 *
 * Renders `.rwiki/knowledge/**\/*.md` into a fast, self-contained static Wiki site
 * (multi-level collapsible sidebar, client-side Cmd/Ctrl+K full-text search,
 * light/dark color-scheme toggle, sticky TOC, copy-code, clickable GitHub source
 * line citations, progressive Mermaid rendering, mobile scroll-snap drawer),
 * pushes it to the `gh-pages` branch without touching your working tree, and
 * automatically enables GitHub Pages via `gh api` (zero manual browser clicks).
 *
 * Usage:
 *   node scripts/publish-github-pages.mjs [repoPath] [options]
 *
 * Options:
 *   --branch <name>     Target Pages branch (default: gh-pages)
 *   --dry-run <outDir>  Render static site into <outDir> without pushing or calling GitHub API
 *   --no-api            Push branch only; skip calling `gh api` to enable Pages
 *   -h, --help          Show help
 */

import { execFile } from "node:child_process";
import * as fs from "node:fs/promises";
import * as os from "node:os";
import * as path from "node:path";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);

const KIND_ORDER = [
  "overview",
  "architecture",
  "module",
  "interface",
  "workflow",
  "invariant",
  "decision",
  "testing",
  "troubleshooting",
  "lesson",
];

const KIND_LABELS_ZH = {
  overview: "总览",
  architecture: "架构",
  module: "模块",
  interface: "接口",
  workflow: "流程",
  invariant: "约束",
  decision: "决策",
  testing: "测试",
  troubleshooting: "排障",
  lesson: "经验",
};

const RESERVED_SLUGS = new Set(["index", "404", "assets"]);

function buildEnv() {
  const env = { ...process.env, GIT_TERMINAL_PROMPT: "0", GH_PROMPT_DISABLED: "1" };
  if (process.platform !== "win32") {
    const parts = (env.PATH || "").split(":").filter(Boolean);
    for (const dir of ["/opt/homebrew/bin", "/usr/local/bin", path.join(os.homedir(), ".local", "bin")]) {
      if (!parts.includes(dir)) parts.push(dir);
    }
    env.PATH = parts.join(":");
  }
  return env;
}

async function runCmd(bin, cwd, args, timeoutMs = 20_000) {
  try {
    const { stdout, stderr } = await execFileAsync(bin, args, {
      cwd,
      timeout: timeoutMs,
      maxBuffer: 4 * 1024 * 1024,
      env: buildEnv(),
    });
    return { ok: true, stdout: stdout.trim(), stderr: stderr.trim() };
  } catch (err) {
    return {
      ok: false,
      stdout: String(err?.stdout ?? "").trim(),
      stderr: String(err?.stderr ?? err?.message ?? "").trim(),
    };
  }
}

function parseGithubRemoteUrl(remoteUrl) {
  const raw = (remoteUrl || "").trim();
  if (!raw) return null;
  const patterns = [
    /^https?:\/\/(?:[^/@]+@)?([^/]+)\/([A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+?)(?:\.git)?\/?$/i,
    /^(?:[^@]+@)?([^:]+):([A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+?)(?:\.git)?\/?$/,
    /^ssh:\/\/(?:[^/@]+@)?([^/:]+)(?::\d+)?\/([A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+?)(?:\.git)?\/?$/i,
  ];
  for (const re of patterns) {
    const m = raw.match(re);
    if (!m) continue;
    const host = m[1].toLowerCase();
    if (host === "github.com" || host.endsWith(".github.com")) {
      return { host, ownerRepo: m[2] };
    }
  }
  return null;
}

function deriveExpectedPagesUrl(ownerRepo, host = "github.com") {
  const parts = (ownerRepo || "").split("/").filter(Boolean);
  if (parts.length !== 2) return "";
  const [owner, repo] = parts;
  if (host === "github.com") {
    if (repo.toLowerCase() === `${owner.toLowerCase()}.github.io`) {
      return `https://${owner.toLowerCase()}.github.io/`;
    }
    return `https://${owner.toLowerCase()}.github.io/${repo}/`;
  }
  return `https://${host}/pages/${owner}/${repo}/`;
}

function sanitizeBranchName(name) {
  const cleaned = (name || "").trim();
  if (!cleaned || cleaned === "HEAD") return "";
  if (!/^[A-Za-z0-9._/-]+$/.test(cleaned)) return "";
  if (cleaned.includes("..") || cleaned.startsWith("/") || cleaned.endsWith("/")) return "";
  return cleaned;
}

function escapeHtml(text) {
  return String(text)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function sanitizeHref(raw) {
  const trimmed = String(raw || "").trim();
  if (!trimmed) return "#";
  if (
    trimmed.startsWith("#") ||
    trimmed.startsWith("/") ||
    trimmed.startsWith("./") ||
    trimmed.startsWith("../")
  ) {
    return trimmed;
  }
  const lower = trimmed.toLowerCase();
  if (lower.startsWith("http://") || lower.startsWith("https://") || lower.startsWith("mailto:")) {
    return trimmed;
  }
  if (/^[a-z0-9_.-]+\.html(?:#[^\s]*)?$/i.test(trimmed)) return trimmed;
  if (/^[a-z][a-z0-9+.-]*:/i.test(trimmed)) return "#";
  return trimmed;
}

function unquoteYaml(val) {
  const s = val.trim();
  if (s.length >= 2 && s[0] === "'" && s[s.length - 1] === "'") {
    return s.slice(1, -1).replace(/''/g, "'");
  }
  if (s.length >= 2 && s[0] === '"' && s[s.length - 1] === '"') {
    try {
      const parsed = JSON.parse(s);
      return typeof parsed === "string" ? parsed : s.slice(1, -1);
    } catch {
      return s.slice(1, -1);
    }
  }
  return s;
}

function parseEntryMarkdown(raw, relId, relPath) {
  const normalized = raw.replace(/\r\n/g, "\n");
  let id = relId;
  let kind = "";
  let title = "";
  let summary = "";
  let originAt = "";
  let originCommit = "";
  const tags = [];
  const related = [];
  let body = normalized;

  if (normalized.startsWith("---\n")) {
    const endIdx = normalized.indexOf("\n---\n", 4);
    if (endIdx !== -1) {
      const header = normalized.slice(4, endIdx);
      body = normalized.slice(endIdx + 5).replace(/^\n+/, "");
      const lines = header.split("\n");
      let currentList = null;
      let inOrigin = false;
      let i = 0;
      while (i < lines.length) {
        const line = lines[i];
        if (currentList && /^\s+-\s+/.test(line)) {
          const item = unquoteYaml(line.replace(/^\s+-\s+/, ""));
          if (item) {
            if (currentList === "tags") tags.push(item);
            else related.push(item);
          }
          i += 1;
          continue;
        }
        if (inOrigin && /^\s+[A-Za-z0-9_-]+:\s*/.test(line)) {
          const om = line.match(/^\s+([A-Za-z0-9_-]+):\s*(.*)$/);
          if (om) {
            const ov = unquoteYaml(om[2]);
            if (om[1] === "at") originAt = ov;
            else if (om[1] === "commit") originCommit = ov;
          }
          i += 1;
          continue;
        }
        const m = line.match(/^([A-Za-z0-9_-]+):\s*(.*)$/);
        if (m) {
          const key = m[1];
          const val = m[2].trim();
          currentList = null;
          inOrigin = false;
          if (key === "id" || key === "kind" || key === "title" || key === "summary") {
            if (val === "|" || val === ">" || val === "|-" || val === ">-") {
              const block = [];
              i += 1;
              while (i < lines.length && (lines[i].startsWith("  ") || lines[i] === "")) {
                block.push(lines[i].startsWith("  ") ? lines[i].slice(2) : "");
                i += 1;
              }
              const joined = val.startsWith(">")
                ? block.map((x) => x.trim()).filter(Boolean).join(" ")
                : block.join("\n").trim();
              if (key === "id" && joined) id = joined;
              else if (key === "kind") kind = joined;
              else if (key === "title") title = joined;
              else if (key === "summary") summary = joined;
              continue;
            } else if (val) {
              const u = unquoteYaml(val);
              if (key === "id") id = u;
              else if (key === "kind") kind = u;
              else if (key === "title") title = u;
              else if (key === "summary") summary = u;
            }
          } else if (key === "tags" || key === "related") {
            if (val.startsWith("[") && val.endsWith("]")) {
              const inner = val.slice(1, -1).trim();
              if (inner) {
                for (const part of inner.split(",")) {
                  const u = unquoteYaml(part);
                  if (u) {
                    if (key === "tags") tags.push(u);
                    else related.push(u);
                  }
                }
              }
            } else if (!val) {
              currentList = key;
            }
          } else if (key === "origin" && !val) {
            inOrigin = true;
          }
        }
        i += 1;
      }
    }
  }

  if (!title) {
    const h1 = body.match(/^#\s+(.+)$/m);
    if (h1) title = h1[1].trim();
  }
  return {
    id: id || relId,
    slug: "",
    href: "",
    kind: kind || "module",
    title: title || relId,
    summary,
    tags,
    related,
    originAt,
    originCommit,
    body,
    relPath,
  };
}

function slugifyEntryId(entryId) {
  const base = entryId
    .replace(/^\/+|\/+$/g, "")
    .replace(/\//g, "--")
    .replace(/[^A-Za-z0-9._\u4e00-\u9fff-]/g, "-")
    .replace(/-{3,}/g, "--");
  if (!base || RESERVED_SLUGS.has(base.toLowerCase())) {
    return `doc-${base || "entry"}`;
  }
  return base;
}

function slugifyHeading(text, used) {
  const plain = text
    .replace(/`([^`]+)`/g, "$1")
    .replace(/\[([^\]]+)\]\([^)]+\)/g, "$1")
    .replace(/[*_~]/g, "")
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s_-]+/gu, "")
    .replace(/\s+/g, "-")
    .replace(/-+/g, "-")
    .replace(/^-|-$/g, "");
  const base = plain || "section";
  let candidate = base;
  let n = 2;
  while (used.has(candidate)) {
    candidate = `${base}-${n}`;
    n += 1;
  }
  used.add(candidate);
  return candidate;
}

function stripMarkdownToPlainText(md) {
  return md
    .replace(/```[\s\S]*?```/g, " ")
    .replace(/~~~[\s\S]*?~~~/g, " ")
    .replace(/!\[[^\]]*\]\([^)]*\)/g, " ")
    .replace(/\[([^\]]+)\]\([^)]*\)/g, "$1")
    .replace(/`([^`]+)`/g, "$1")
    .replace(/^#{1,6}\s+/gm, "")
    .replace(/^>\s?/gm, "")
    .replace(/[*_~|]/g, " ")
    .replace(/\s+/g, " ")
    .trim();
}

function resolveWikiHref(rawTarget, ctx) {
  const [rawPath, rawHash] = rawTarget.split("#");
  const hash = rawHash ? `#${rawHash}` : "";
  const cleaned = rawPath.trim().replace(/^\.\/+/, "").replace(/\.md$/i, "");
  if (!cleaned) return null;
  if (ctx.entriesById.has(cleaned)) return `${ctx.entriesById.get(cleaned).href}${hash}`;
  const curDir = ctx.currentEntryId.includes("/")
    ? ctx.currentEntryId.slice(0, ctx.currentEntryId.lastIndexOf("/"))
    : "";
  if (curDir) {
    const joined = path.posix.normalize(path.posix.join(curDir, cleaned));
    if (ctx.entriesById.has(joined)) return `${ctx.entriesById.get(joined).href}${hash}`;
  }
  return null;
}

function renderInline(text, ctx) {
  const tokens = [];
  const placeholder = (html) => {
    const idx = tokens.length;
    tokens.push(html);
    return `\u0000TOK${idx}\u0000`;
  };

  let s = text.replace(/`([^`\n]+)`/g, (_m, code) => {
    const trimmed = code.trim();
    const cite = trimmed.match(/^([A-Za-z0-9_./-]+\.[A-Za-z0-9_+-]+):(\d+)(?:-(\d+))?$/);
    if (cite && ctx.ownerRepo && ctx.knownFiles.has(cite[1])) {
      const encodedPath = cite[1].split("/").map(encodeURIComponent).join("/");
      const encodedBranch = ctx.branch.split("/").map(encodeURIComponent).join("/");
      const anchor = cite[3] ? `#L${cite[2]}-L${cite[3]}` : `#L${cite[2]}`;
      const url = `https://github.com/${ctx.ownerRepo}/blob/${encodedBranch}/${encodedPath}${anchor}`;
      return placeholder(
        `<a class="cite-link" href="${escapeHtml(url)}" target="_blank" rel="noopener noreferrer" title="在 GitHub 查看源码 ${escapeHtml(trimmed)}"><code>${escapeHtml(trimmed)}</code></a>`,
      );
    }
    if (ctx.entriesById.has(trimmed) && trimmed !== ctx.currentEntryId) {
      const target = ctx.entriesById.get(trimmed);
      return placeholder(
        `<a class="wiki-ref" href="${escapeHtml(target.href)}" title="${escapeHtml(target.title)}"><code>${escapeHtml(trimmed)}</code></a>`,
      );
    }
    return placeholder(`<code>${escapeHtml(code)}</code>`);
  });

  s = escapeHtml(s);

  s = s.replace(/\[\[([^\]|]+)(?:\|([^\]]+))?\]\]/g, (_m, p1, p2) => {
    const label = p1.trim();
    const targetId = (p2 ?? p1).trim();
    const entry = ctx.entriesById.get(targetId);
    if (entry) return placeholder(`<a href="${escapeHtml(entry.href)}">${escapeHtml(label)}</a>`);
    return escapeHtml(label);
  });

  s = s.replace(/!\[([^\]]*)\]\(([^)\s]+)(?:\s+&quot;([^&]*)&quot;)?\)/g, (_m, alt, url, title) => {
    const safeUrl = sanitizeHref(url.replace(/&amp;/g, "&"));
    return placeholder(`<img src="${escapeHtml(safeUrl)}" alt="${alt}" loading="lazy"${title ? ` title="${title}"` : ""} />`);
  });

  s = s.replace(/\[([^\]]+)\]\(([^)\s]+)(?:\s+&quot;([^&]*)&quot;)?\)/g, (_m, label, url, title) => {
    const rawUrl = url.replace(/&amp;/g, "&");
    const finalHref = resolveWikiHref(rawUrl, ctx) ?? sanitizeHref(rawUrl);
    const extra = /^https?:\/\//i.test(finalHref) ? ' target="_blank" rel="noopener noreferrer"' : "";
    return placeholder(`<a href="${escapeHtml(finalHref)}"${title ? ` title="${title}"` : ""}${extra}>${label}</a>`);
  });

  s = s.replace(/\*\*\*([^*]+)\*\*\*/g, "<strong><em>$1</em></strong>");
  s = s.replace(/\*\*([^*\n]+)\*\*/g, "<strong>$1</strong>");
  s = s.replace(/__([^_\n]+)__/g, "<strong>$1</strong>");
  s = s.replace(/(^|[^\w])\*([^*\n]+)\*(?!\w)/g, "$1<em>$2</em>");
  s = s.replace(/~~([^~\n]+)~~/g, "<del>$1</del>");

  let guard = 0;
  while (s.includes("\u0000TOK") && guard < 10) {
    s = s.replace(/\u0000TOK(\d+)\u0000/g, (_m, idx) => tokens[Number(idx)] ?? "");
    guard += 1;
  }
  return s;
}

function splitTableCells(line) {
  const trimmed = line.trim().replace(/^\|/, "").replace(/\|$/, "");
  const cells = [];
  let cur = "";
  let inCode = false;
  for (let i = 0; i < trimmed.length; i += 1) {
    const ch = trimmed[i];
    if (ch === "\\" && i + 1 < trimmed.length && trimmed[i + 1] === "|") {
      cur += "|";
      i += 1;
      continue;
    }
    if (ch === "`") {
      inCode = !inCode;
      cur += ch;
      continue;
    }
    if (ch === "|" && !inCode) {
      cells.push(cur.trim());
      cur = "";
      continue;
    }
    cur += ch;
  }
  cells.push(cur.trim());
  return cells;
}

function isTableSeparator(line) {
  const trimmed = line.trim();
  if (!trimmed.includes("|") || !trimmed.includes("-")) return false;
  const cells = splitTableCells(trimmed);
  return cells.length > 0 && cells.every((c) => /^:?-{3,}:?$/.test(c.trim()));
}

function parseTableAlignments(line) {
  return splitTableCells(line).map((c) => {
    const t = c.trim();
    if (t.startsWith(":") && t.endsWith(":")) return "center";
    if (t.endsWith(":")) return "right";
    if (t.startsWith(":")) return "left";
    return "";
  });
}

function parseListBlock(lines, startIdx, ctx) {
  const firstMatch = lines[startIdx].match(/^(\s*)([-*+]|\d+\.)\s+(.*)$/);
  if (!firstMatch) return { html: "", nextIndex: startIdx };

  const baseIndent = firstMatch[1].length;
  const isOrdered = /^\d+\.$/.test(firstMatch[2]);
  const tag = isOrdered ? "ol" : "ul";
  const items = [];
  let i = startIdx;

  while (i < lines.length) {
    const line = lines[i];
    if (!line.trim()) {
      if (
        i + 1 < lines.length &&
        lines[i + 1].match(/^(\s*)([-*+]|\d+\.)\s+/) &&
        (lines[i + 1].match(/^(\s*)/)?.[1].length ?? 0) === baseIndent
      ) {
        i += 1;
        continue;
      }
      break;
    }
    const m = line.match(/^(\s*)([-*+]|\d+\.)\s+(.*)$/);
    if (!m) break;
    const indent = m[1].length;
    const itemOrdered = /^\d+\.$/.test(m[2]);
    if (indent < baseIndent) break;
    if (indent > baseIndent) {
      const nested = parseListBlock(lines, i, ctx);
      if (items.length > 0) {
        items[items.length - 1] = items[items.length - 1].replace(/<\/li>$/, `${nested.html}</li>`);
      } else {
        items.push(`<li>${nested.html}</li>`);
      }
      i = nested.nextIndex;
      continue;
    }
    if (itemOrdered !== isOrdered) break;

    let itemText = m[3];
    i += 1;
    while (
      i < lines.length &&
      lines[i].trim() &&
      !/^(\s*)([-*+]|\d+\.)\s+/.test(lines[i]) &&
      !/^\s*(?:```|~~~|#|>)/.test(lines[i]) &&
      (lines[i].match(/^(\s*)/)?.[1].length ?? 0) > baseIndent
    ) {
      itemText += " " + lines[i].trim();
      i += 1;
    }

    const taskMatch = itemText.match(/^\[([ xX])\]\s+(.*)$/);
    if (taskMatch) {
      const checked = taskMatch[1].toLowerCase() === "x";
      items.push(
        `<li class="task-item"><input type="checkbox" disabled${checked ? " checked" : ""} /> <span>${renderInline(taskMatch[2], ctx)}</span></li>`,
      );
    } else {
      items.push(`<li>${renderInline(itemText, ctx)}</li>`);
    }
  }
  return { html: `<${tag}>${items.join("")}</${tag}>`, nextIndex: i };
}

function renderMarkdownToHtml(markdown, ctx) {
  const lines = markdown.replace(/\r\n/g, "\n").split("\n");
  const out = [];
  const headings = [];
  const usedIds = new Set();
  let i = 0;

  const isBlockStart = (idx) => {
    if (idx >= lines.length) return true;
    const l = lines[idx];
    if (!l.trim()) return true;
    if (/^\s*(?:```|~~~)/.test(l)) return true;
    if (/^#{1,6}\s+/.test(l)) return true;
    if (/^\s*([-*_])(?:\s*\1){2,}\s*$/.test(l)) return true;
    if (/^\s*>\s?/.test(l)) return true;
    if (/^\s*(?:[-*+]|\d+\.)\s+/.test(l)) return true;
    if (l.includes("|") && idx + 1 < lines.length && isTableSeparator(lines[idx + 1])) return true;
    return false;
  };

  while (i < lines.length) {
    const line = lines[i];
    if (!line.trim()) { i += 1; continue; }

    const fenceMatch = line.match(/^(\s*)(`{3,}|~{3,})\s*([^\s`~]*)/);
    if (fenceMatch) {
      const fenceChar = fenceMatch[2][0];
      const fenceLen = fenceMatch[2].length;
      const lang = (fenceMatch[3] || "").toLowerCase();
      const codeLines = [];
      i += 1;
      const closeRe = new RegExp(`^\\s*${fenceChar}{${fenceLen},}\\s*$`);
      while (i < lines.length && !closeRe.test(lines[i])) {
        codeLines.push(lines[i]);
        i += 1;
      }
      if (i < lines.length) i += 1;
      const rawCode = codeLines.join("\n");
      if (lang === "mermaid") {
        out.push(`<div class="mermaid-card"><div class="mermaid-header"><span>Mermaid 架构图</span></div><pre class="mermaid">${escapeHtml(rawCode)}</pre></div>`);
      } else {
        const langLabel = lang || "text";
        out.push(`<div class="code-block"><div class="code-header"><span class="code-lang">${escapeHtml(langLabel)}</span><button type="button" class="copy-btn" data-copy-code aria-label="复制代码">复制</button></div><pre><code class="language-${escapeHtml(langLabel)}">${escapeHtml(rawCode)}</code></pre></div>`);
      }
      continue;
    }

    const headingMatch = line.match(/^(#{1,6})\s+(.+?)\s*#*\s*$/);
    if (headingMatch) {
      const level = headingMatch[1].length;
      const rawText = headingMatch[2].trim();
      const id = slugifyHeading(rawText, usedIds);
      const plainText = rawText.replace(/`([^`]+)`/g, "$1").replace(/\[([^\]]+)\]\([^)]+\)/g, "$1").replace(/[*_~]/g, "").trim();
      if (level >= 2 && level <= 3) headings.push({ id, text: plainText, level });
      out.push(`<h${level} id="${escapeHtml(id)}"><a class="heading-anchor" href="#${escapeHtml(id)}" aria-hidden="true">#</a>${renderInline(rawText, ctx)}</h${level}>`);
      i += 1;
      continue;
    }

    if (/^\s*([-*_])(?:\s*\1){2,}\s*$/.test(line)) { out.push("<hr />"); i += 1; continue; }

    if (line.includes("|") && i + 1 < lines.length && isTableSeparator(lines[i + 1])) {
      const headers = splitTableCells(line);
      const aligns = parseTableAlignments(lines[i + 1]);
      i += 2;
      const rows = [];
      while (i < lines.length && lines[i].trim() && lines[i].includes("|")) {
        rows.push(splitTableCells(lines[i]));
        i += 1;
      }
      const thead = headers.map((c, col) => `<th${aligns[col] ? ` style="text-align:${aligns[col]}"` : ""}>${renderInline(c, ctx)}</th>`).join("");
      const tbody = rows.map((row) => `<tr>${headers.map((_, col) => `<td${aligns[col] ? ` style="text-align:${aligns[col]}"` : ""}>${renderInline(row[col] ?? "", ctx)}</td>`).join("")}</tr>`).join("");
      out.push(`<div class="table-wrap"><table><thead><tr>${thead}</tr></thead><tbody>${tbody}</tbody></table></div>`);
      continue;
    }

    if (/^\s*>\s?/.test(line)) {
      const qLines = [];
      while (i < lines.length && /^\s*>\s?/.test(lines[i])) {
        qLines.push(lines[i].replace(/^\s*>\s?/, ""));
        i += 1;
      }
      const alertMatch = qLines[0]?.match(/^\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*$/i);
      if (alertMatch) {
        const alertType = alertMatch[1].toLowerCase();
        const labels = { note: "说明", tip: "提示", important: "重要", warning: "注意", caution: "警示" };
        const inner = renderMarkdownToHtml(qLines.slice(1).join("\n"), ctx);
        out.push(`<div class="callout callout-${alertType}"><div class="callout-title">${labels[alertType] ?? alertMatch[1]}</div><div class="callout-body">${inner.html}</div></div>`);
      } else {
        const inner = renderMarkdownToHtml(qLines.join("\n"), ctx);
        out.push(`<blockquote>${inner.html}</blockquote>`);
      }
      continue;
    }

    if (/^(\s*)([-*+]|\d+\.)\s+/.test(line)) {
      const listHtml = parseListBlock(lines, i, ctx);
      out.push(listHtml.html);
      i = listHtml.nextIndex;
      continue;
    }

    const pLines = [line.trim()];
    i += 1;
    while (i < lines.length && !isBlockStart(i)) {
      pLines.push(lines[i].trim());
      i += 1;
    }
    out.push(`<p>${renderInline(pLines.join(" "), ctx)}</p>`);
  }

  return { html: out.join("\n"), headings };
}

function sortEntries(entries) {
  return [...entries].sort((a, b) => {
    const rank = (e) => {
      if (e.id === "overview") return [0, 0, e.id];
      if (e.id === "architecture") return [1, 0, e.id];
      const kr = KIND_ORDER.indexOf(e.kind);
      return [2, kr === -1 ? KIND_ORDER.length : kr, e.id];
    };
    const ra = rank(a);
    const rb = rank(b);
    if (ra[0] !== rb[0]) return ra[0] - rb[0];
    if (ra[1] !== rb[1]) return ra[1] - rb[1];
    return ra[2].localeCompare(rb[2]);
  });
}

function buildNavTree(entries) {
  const sorted = sortEntries(entries);
  const byId = new Map(sorted.map((e) => [e.id, e]));
  const rootNodes = [];
  const nodeMap = new Map();

  const ensureNode = (key) => {
    if (nodeMap.has(key)) return nodeMap.get(key);
    const entry = byId.get(key) ?? null;
    const seg = key.includes("/") ? key.slice(key.lastIndexOf("/") + 1) : key;
    const node = { key, label: entry?.title ?? seg, entry, children: [] };
    nodeMap.set(key, node);
    if (key.includes("/")) {
      const parent = ensureNode(key.slice(0, key.lastIndexOf("/")));
      parent.children.push(node);
    } else {
      rootNodes.push(node);
    }
    return node;
  };

  for (const e of sorted) {
    const n = ensureNode(e.id);
    n.entry = e;
    n.label = e.title;
  }

  const sortTree = (nodes) => {
    nodes.sort((a, b) => {
      if (a.entry && b.entry) return sortEntries([a.entry, b.entry])[0] === a.entry ? -1 : 1;
      return a.key.localeCompare(b.key);
    });
    for (const n of nodes) if (n.children.length > 0) sortTree(n.children);
  };
  sortTree(rootNodes);
  return rootNodes;
}

function flattenNavEntries(nodes) {
  const res = [];
  const visit = (list) => {
    for (const n of list) {
      if (n.entry) res.push(n.entry);
      if (n.children.length > 0) visit(n.children);
    }
  };
  visit(nodes);
  return res;
}

function nodeContainsEntry(node, targetId) {
  if (node.entry?.id === targetId) return true;
  return node.children.some((c) => nodeContainsEntry(c, targetId));
}

function renderNavHtml(nodes, activeId, depth = 0) {
  return nodes
    .map((node) => {
      const isActive = node.entry?.id === activeId;
      const isBranchActive = nodeContainsEntry(node, activeId);
      if (node.children.length > 0) {
        const openAttr = isBranchActive || depth === 0 ? " open" : "";
        const summaryContent = node.entry
          ? `<a class="nav-link${isActive ? " is-active" : ""}" href="${escapeHtml(node.entry.href)}"${isActive ? ' aria-current="page"' : ""}>${escapeHtml(node.label)}</a>`
          : `<span class="nav-group-label">${escapeHtml(node.label)}</span>`;
        return `<details class="nav-group" data-nav-key="${escapeHtml(node.key)}"${openAttr}><summary class="nav-summary"><span class="nav-chevron" aria-hidden="true"></span>${summaryContent}</summary><div class="nav-children">${renderNavHtml(node.children, activeId, depth + 1)}</div></details>`;
      }
      if (node.entry) {
        return `<a class="nav-link nav-leaf${isActive ? " is-active" : ""}" href="${escapeHtml(node.entry.href)}"${isActive ? ' aria-current="page"' : ""}>${escapeHtml(node.label)}</a>`;
      }
      return "";
    })
    .join("");
}

function buildStaticCss() {
  return `:root {
  --bg-light: #ffffff; --bg-dark: #0b1120;
  --surface-light: #f8fafc; --surface-dark: #111827;
  --surface-elev-light: #f1f5f9; --surface-elev-dark: #1e293b;
  --fg-light: #0f172a; --fg-dark: #f1f5f9;
  --fg-muted-light: #475569; --fg-muted-dark: #94a3b8;
  --border-light: #e2e8f0; --border-dark: #1e293b;
  --accent-light: #2563eb; --accent-dark: #60a5fa;
  --accent-soft-light: #eff6ff; --accent-soft-dark: #172554;
  --code-bg-light: #f8fafc; --code-bg-dark: #0f172a;
  --code-inline-light: #f1f5f9; --code-inline-dark: #1e293b;
  --cite-bg-light: #ecfdf5; --cite-bg-dark: #064e3b;
  --cite-fg-light: #047857; --cite-fg-dark: #6ee7b7;
  --scroll-track-light: #f1f5f9; --scroll-track-dark: #0f172a;
  --scroll-thumb-light: #94a3b8; --scroll-thumb-dark: #475569;
  --bg: var(--bg-light); --surface: var(--surface-light); --surface-elev: var(--surface-elev-light);
  --fg: var(--fg-light); --fg-muted: var(--fg-muted-light); --border: var(--border-light);
  --accent: var(--accent-light); --accent-soft: var(--accent-soft-light);
  --code-bg: var(--code-bg-light); --code-inline: var(--code-inline-light);
  --cite-bg: var(--cite-bg-light); --cite-fg: var(--cite-fg-light);
  --scroll-track: var(--scroll-track-light); --scroll-thumb: var(--scroll-thumb-light);
  color-scheme: light dark;
  --header-h: 56px; --sidebar-w: 276px; --toc-w: 224px; --radius: 10px;
  --font-sans: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif;
  --font-mono: ui-monospace, SFMono-Regular, "JetBrains Mono", Menlo, Monaco, Consolas, monospace;
}
@media (prefers-color-scheme: dark) {
  :root {
    --bg: var(--bg-dark); --surface: var(--surface-dark); --surface-elev: var(--surface-elev-dark);
    --fg: var(--fg-dark); --fg-muted: var(--fg-muted-dark); --border: var(--border-dark);
    --accent: var(--accent-dark); --accent-soft: var(--accent-soft-dark);
    --code-bg: var(--code-bg-dark); --code-inline: var(--code-inline-dark);
    --cite-bg: var(--cite-bg-dark); --cite-fg: var(--cite-fg-dark);
    --scroll-track: var(--scroll-track-dark); --scroll-thumb: var(--scroll-thumb-dark);
  }
}
:root:has(> head > meta[name="color-scheme"][content="dark"]) {
  color-scheme: dark;
  --bg: var(--bg-dark); --surface: var(--surface-dark); --surface-elev: var(--surface-elev-dark);
  --fg: var(--fg-dark); --fg-muted: var(--fg-muted-dark); --border: var(--border-dark);
  --accent: var(--accent-dark); --accent-soft: var(--accent-soft-dark);
  --code-bg: var(--code-bg-dark); --code-inline: var(--code-inline-dark);
  --cite-bg: var(--cite-bg-dark); --cite-fg: var(--cite-fg-dark);
  --scroll-track: var(--scroll-track-dark); --scroll-thumb: var(--scroll-thumb-dark);
}
:root:has(> head > meta[name="color-scheme"][content="light"]) {
  color-scheme: light;
  --bg: var(--bg-light); --surface: var(--surface-light); --surface-elev: var(--surface-elev-light);
  --fg: var(--fg-light); --fg-muted: var(--fg-muted-light); --border: var(--border-light);
  --accent: var(--accent-light); --accent-soft: var(--accent-soft-light);
  --code-bg: var(--code-bg-light); --code-inline: var(--code-inline-light);
  --cite-bg: var(--cite-bg-light); --cite-fg: var(--cite-fg-light);
  --scroll-track: var(--scroll-track-light); --scroll-thumb: var(--scroll-thumb-light);
}
@supports (color: light-dark(white, black)) {
  :root {
    --bg: light-dark(var(--bg-light), var(--bg-dark));
    --surface: light-dark(var(--surface-light), var(--surface-dark));
    --surface-elev: light-dark(var(--surface-elev-light), var(--surface-elev-dark));
    --fg: light-dark(var(--fg-light), var(--fg-dark));
    --fg-muted: light-dark(var(--fg-muted-light), var(--fg-muted-dark));
    --border: light-dark(var(--border-light), var(--border-dark));
    --accent: light-dark(var(--accent-light), var(--accent-dark));
    --accent-soft: light-dark(var(--accent-soft-light), var(--accent-soft-dark));
    --code-bg: light-dark(var(--code-bg-light), var(--code-bg-dark));
    --code-inline: light-dark(var(--code-inline-light), var(--code-inline-dark));
    --cite-bg: light-dark(var(--cite-bg-light), var(--cite-bg-dark));
    --cite-fg: light-dark(var(--cite-fg-light), var(--cite-fg-dark));
    --scroll-track: light-dark(var(--scroll-track-light), var(--scroll-track-dark));
    --scroll-thumb: light-dark(var(--scroll-thumb-light), var(--scroll-thumb-dark));
  }
}
html { accent-color: var(--accent); scrollbar-color: var(--scroll-thumb) var(--scroll-track); scroll-padding-top: calc(var(--header-h) + 20px); }
*, *::before, *::after { box-sizing: border-box; }
body { margin: 0; font-family: var(--font-sans); font-size: 15px; line-height: 1.72; color: var(--fg); background: var(--bg); -webkit-font-smoothing: antialiased; }
.sr-only { position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0,0,0,0); white-space: nowrap; border: 0; }
.theme-toggle .icon-to-light { display: none; }
.theme-toggle .icon-to-dark { display: inline-flex; }
@media (prefers-color-scheme: dark) {
  .theme-toggle .icon-to-light { display: inline-flex; }
  .theme-toggle .icon-to-dark { display: none; }
}
:root:has(> head > meta[name="color-scheme"][content="dark"]) .theme-toggle .icon-to-light { display: inline-flex; }
:root:has(> head > meta[name="color-scheme"][content="dark"]) .theme-toggle .icon-to-dark { display: none; }
:root:has(> head > meta[name="color-scheme"][content="light"]) .theme-toggle .icon-to-light { display: none; }
:root:has(> head > meta[name="color-scheme"][content="light"]) .theme-toggle .icon-to-dark { display: inline-flex; }
.site-header { position: sticky; top: 0; z-index: 30; height: var(--header-h); display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 0 20px; background: color-mix(in srgb, var(--bg) 88%, transparent); backdrop-filter: blur(12px); border-bottom: 1px solid var(--border); }
.header-left, .header-right { display: flex; align-items: center; gap: 10px; min-width: 0; }
.brand { display: inline-flex; align-items: center; gap: 8px; text-decoration: none; color: var(--fg); font-weight: 700; font-size: 15px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.brand-badge { font-size: 11px; font-weight: 600; padding: 2px 7px; border-radius: 999px; background: var(--accent-soft); color: var(--accent); }
.icon-btn { display: inline-flex; align-items: center; justify-content: center; gap: 6px; height: 34px; padding: 0 10px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); color: var(--fg); font: inherit; font-size: 13px; cursor: pointer; text-decoration: none; }
.icon-btn:hover { border-color: var(--accent); background: var(--surface-elev); }
.search-trigger { min-width: 200px; justify-content: space-between; color: var(--fg-muted); }
.kbd { font-family: var(--font-mono); font-size: 11px; padding: 1px 6px; border-radius: 5px; border: 1px solid var(--border); background: var(--bg); color: var(--fg-muted); }
.menu-btn { display: none; width: 34px; padding: 0; }
.layout-shell { max-width: 1460px; margin: 0 auto; display: grid; grid-template-columns: var(--sidebar-w) minmax(0, 1fr) var(--toc-w); align-items: start; }
.sidebar { position: sticky; top: var(--header-h); height: calc(100vh - var(--header-h)); overflow-y: auto; padding: 16px 14px 32px; border-right: 1px solid var(--border); background: var(--surface); scrollbar-width: thin; }
.sidebar-filter { width: 100%; height: 32px; padding: 0 10px; margin-bottom: 12px; border-radius: 7px; border: 1px solid var(--border); background: var(--bg); color: var(--fg); font: inherit; font-size: 12.5px; }
.nav-tree { display: flex; flex-direction: column; gap: 2px; }
.nav-group { margin: 1px 0; }
.nav-summary { list-style: none; display: flex; align-items: center; gap: 4px; cursor: pointer; border-radius: 7px; user-select: none; }
.nav-summary::-webkit-details-marker { display: none; }
.nav-chevron { width: 16px; height: 16px; flex-shrink: 0; display: inline-flex; align-items: center; justify-content: center; color: var(--fg-muted); }
.nav-chevron::before { content: "▸"; font-size: 11px; transition: transform 0.15s ease; }
.nav-group[open] > .nav-summary > .nav-chevron::before { transform: rotate(90deg); }
.nav-children { margin-left: 11px; padding-left: 10px; border-left: 1px solid var(--border); display: flex; flex-direction: column; gap: 2px; margin-top: 2px; }
.nav-link, .nav-group-label { display: block; flex: 1; padding: 5px 8px; border-radius: 6px; font-size: 13px; line-height: 1.45; color: var(--fg-muted); text-decoration: none; word-break: break-word; }
.nav-group-label { font-weight: 600; color: var(--fg); }
.nav-link:hover { color: var(--fg); background: var(--surface-elev); }
.nav-link.is-active { color: var(--accent); background: var(--accent-soft); font-weight: 600; }
.content-wrap { min-width: 0; padding: 32px 44px 64px; max-width: 900px; width: 100%; margin: 0 auto; }
.doc-meta-top { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-bottom: 10px; font-size: 12px; color: var(--fg-muted); }
.kind-pill { padding: 2px 8px; border-radius: 999px; background: var(--accent-soft); color: var(--accent); font-weight: 600; font-size: 11.5px; }
.doc-title { margin: 0 0 14px; font-size: clamp(1.65rem, 2.4vw, 2.1rem); line-height: 1.25; letter-spacing: -0.02em; }
.doc-summary { margin: 0 0 24px; padding: 14px 16px; border-radius: var(--radius); border: 1px solid var(--border); border-left: 3px solid var(--accent); background: var(--surface); color: var(--fg-muted); font-size: 14px; line-height: 1.65; }
.prose h1, .prose h2, .prose h3, .prose h4 { font-weight: 700; line-height: 1.35; margin-top: 1.9em; margin-bottom: 0.7em; position: relative; }
.prose h2 { font-size: 1.38rem; padding-bottom: 0.35em; border-bottom: 1px solid var(--border); }
.prose h3 { font-size: 1.12rem; }
.heading-anchor { position: absolute; left: -1.1em; color: var(--accent); text-decoration: none; opacity: 0; }
.prose h1:hover .heading-anchor, .prose h2:hover .heading-anchor, .prose h3:hover .heading-anchor, .heading-anchor:focus { opacity: 1; }
.prose p { margin: 0 0 1em; }
.prose ul, .prose ol { margin: 0 0 1.1em; padding-left: 1.55em; }
.prose li { margin: 0.3em 0; }
.prose li.task-item { list-style: none; margin-left: -1.2em; }
.prose hr { border: 0; border-top: 1px solid var(--border); margin: 2em 0; }
.prose a { color: var(--accent); text-decoration: underline; text-underline-offset: 3px; }
.prose code { font-family: var(--font-mono); font-size: 0.87em; padding: 0.14em 0.38em; border-radius: 5px; background: var(--code-inline); word-break: break-word; }
.prose a.cite-link { text-decoration: none; }
.prose a.cite-link code { background: var(--cite-bg); color: var(--cite-fg); border: 1px solid color-mix(in srgb, var(--cite-fg) 22%, transparent); }
.prose a.wiki-ref { text-decoration: none; }
.prose a.wiki-ref code { background: var(--accent-soft); color: var(--accent); }
.code-block, .mermaid-card { margin: 1.25em 0; border-radius: var(--radius); border: 1px solid var(--border); background: var(--code-bg); overflow: hidden; }
.code-header, .mermaid-header { display: flex; align-items: center; justify-content: space-between; padding: 7px 12px; font-size: 11.5px; color: var(--fg-muted); background: var(--surface); border-bottom: 1px solid var(--border); }
.copy-btn { padding: 2px 9px; border-radius: 6px; border: 1px solid var(--border); background: var(--bg); color: var(--fg-muted); font: inherit; font-size: 11.5px; cursor: pointer; }
.copy-btn:hover { color: var(--fg); border-color: var(--accent); }
.code-block pre { margin: 0; padding: 14px 16px; overflow-x: auto; line-height: 1.55; font-size: 13px; }
.code-block pre code { padding: 0; background: transparent; word-break: normal; }
.mermaid-card pre.mermaid { margin: 0; padding: 16px; overflow-x: auto; font-family: var(--font-mono); font-size: 12.5px; white-space: pre; }
.mermaid-card .mermaid-rendered { padding: 16px; overflow-x: auto; display: flex; justify-content: center; }
.mermaid-card svg { max-width: 100%; height: auto; }
.table-wrap { margin: 1.25em 0; overflow-x: auto; border-radius: var(--radius); border: 1px solid var(--border); }
.prose table { width: 100%; border-collapse: collapse; font-size: 13.5px; }
.prose th, .prose td { padding: 9px 12px; border-bottom: 1px solid var(--border); text-align: left; vertical-align: top; }
.prose thead th { background: var(--surface); font-weight: 600; white-space: nowrap; }
.prose tbody tr:last-child td { border-bottom: 0; }
.prose blockquote { margin: 1.2em 0; padding: 10px 16px; border-left: 3px solid var(--border); background: var(--surface); color: var(--fg-muted); border-radius: 0 8px 8px 0; }
.callout { margin: 1.2em 0; padding: 12px 16px; border-radius: var(--radius); border: 1px solid var(--border); border-left: 4px solid var(--accent); background: var(--surface); }
.callout-title { font-weight: 700; font-size: 13px; margin-bottom: 6px; color: var(--accent); }
.callout-warning, .callout-caution { border-left-color: #d97706; }
.callout-warning .callout-title, .callout-caution .callout-title { color: #d97706; }
.callout-tip { border-left-color: #059669; }
.callout-tip .callout-title { color: #059669; }
.tag-row { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 28px; }
.tag-chip { font-size: 11.5px; padding: 2px 9px; border-radius: 999px; border: 1px solid var(--border); background: var(--surface); color: var(--fg-muted); }
.related-box { margin-top: 28px; padding: 16px 18px; border-radius: var(--radius); border: 1px solid var(--border); background: var(--surface); }
.related-box h3 { margin: 0 0 10px; font-size: 13.5px; }
.related-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(210px, 1fr)); gap: 8px; }
.related-card { display: block; padding: 9px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--bg); text-decoration: none; color: var(--fg); font-size: 13px; font-weight: 500; }
.related-card:hover { border-color: var(--accent); color: var(--accent); }
.pager { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; margin-top: 32px; padding-top: 22px; border-top: 1px solid var(--border); }
.pager-card { display: flex; flex-direction: column; gap: 3px; padding: 12px 14px; border-radius: var(--radius); border: 1px solid var(--border); text-decoration: none; color: var(--fg); background: var(--surface); }
.pager-card:hover { border-color: var(--accent); }
.pager-card.next { text-align: right; }
.pager-label { font-size: 11.5px; color: var(--fg-muted); }
.pager-title { font-size: 13.5px; font-weight: 600; color: var(--accent); }
.site-footer { margin-top: 32px; padding-top: 16px; border-top: 1px solid var(--border); font-size: 12px; color: var(--fg-muted); display: flex; flex-wrap: wrap; justify-content: space-between; gap: 8px; }
.site-footer a { color: var(--fg-muted); }
.toc { position: sticky; top: var(--header-h); max-height: calc(100vh - var(--header-h)); overflow-y: auto; padding: 24px 16px 32px 12px; font-size: 12.5px; scrollbar-width: thin; }
.toc-title { font-size: 11.5px; font-weight: 700; color: var(--fg-muted); margin: 0 0 10px; }
.toc-list { list-style: none; margin: 0; padding: 0; border-left: 1px solid var(--border); }
.toc-item a { display: block; padding: 4px 0 4px 12px; color: var(--fg-muted); text-decoration: none; line-height: 1.4; border-left: 2px solid transparent; margin-left: -1px; }
.toc-item.lvl-3 a { padding-left: 22px; font-size: 12px; }
.toc-item a:hover, .toc-item a.is-active { color: var(--accent); border-left-color: var(--accent); }
dialog.SearchDialog { width: min(640px, calc(100vw - 24px)); max-height: min(76vh, 620px); padding: 0; border: 1px solid var(--border); border-radius: 14px; background: var(--bg); color: var(--fg); box-shadow: 0 24px 64px rgba(0,0,0,0.28); overflow: hidden; margin-top: min(10vh, 72px); }
dialog.SearchDialog::backdrop { background: rgba(2,6,23,0.55); backdrop-filter: blur(3px); }
.search-shell { display: flex; flex-direction: column; max-height: min(76vh, 620px); }
.search-head { display: flex; align-items: center; gap: 8px; padding: 12px 14px; border-bottom: 1px solid var(--border); }
.search-input { flex: 1; border: 0; background: transparent; color: var(--fg); font: inherit; font-size: 15px; outline: none; }
.search-results { overflow-y: auto; padding: 8px; display: flex; flex-direction: column; gap: 4px; }
.search-hit { display: block; padding: 10px 12px; border-radius: 9px; text-decoration: none; color: var(--fg); border: 1px solid transparent; }
.search-hit:hover, .search-hit.is-selected { background: var(--surface); border-color: var(--accent); }
.search-hit-title { font-weight: 600; font-size: 14px; color: var(--accent); }
.search-hit-meta { font-size: 11.5px; color: var(--fg-muted); margin-top: 2px; }
.search-hit-snippet { font-size: 12.5px; color: var(--fg-muted); margin-top: 4px; line-height: 1.45; }
.search-empty { padding: 24px 16px; text-align: center; color: var(--fg-muted); font-size: 13.5px; }
.Drawer { --drawer-width: min(20em, 80dvw, 100dvw - 24px); --drawer-backdrop: 0; inset: 0; width: auto; height: auto; max-width: none; max-height: none; margin: 0; padding: 0; background: transparent; border: 0; overflow: visible; }
.Drawer::backdrop { background: #000; opacity: calc(var(--drawer-backdrop) / 2); }
.Drawer-scroller { position: relative; display: grid; grid-template-columns: var(--drawer-width) 100%; overflow-x: scroll; overscroll-behavior: none; scrollbar-width: none; scroll-snap-type: x mandatory; }
@media (prefers-reduced-motion: no-preference) { .Drawer-scroller { scroll-behavior: smooth; } }
.Drawer-scroller::after { content: ""; scroll-snap-align: end; scroll-initial-target: nearest; }
.Drawer-sheet { display: grid; grid-template-rows: auto 1fr; height: 100svh; background: var(--surface); color: var(--fg); border-right: 1px solid var(--border); overflow-y: auto; scroll-snap-align: start; padding: 14px; }
.Drawer-head { display: flex; align-items: center; justify-content: space-between; padding-bottom: 10px; margin-bottom: 10px; border-bottom: 1px solid var(--border); font-weight: 700; }
@supports (animation-timeline: scroll()) {
  .Drawer { timeline-scope: --drawer-fade; animation: fade-drawer-backdrop linear both; animation-timeline: --drawer-fade; }
  .Drawer-scroller { scroll-timeline: --drawer-fade x; }
  @property --drawer-backdrop { syntax: "<number>"; inherits: true; initial-value: 0; }
  @keyframes fade-drawer-backdrop { 0% { --drawer-backdrop: 1; } 100% { --drawer-backdrop: 0; } }
}
@media (max-width: 1180px) { .layout-shell { grid-template-columns: var(--sidebar-w) minmax(0, 1fr); } .toc { display: none; } }
@media (max-width: 860px) {
  .layout-shell { grid-template-columns: minmax(0, 1fr); }
  .sidebar { display: none; }
  .menu-btn { display: inline-flex; }
  .content-wrap { padding: 20px 18px 48px; }
  .search-trigger { min-width: auto; }
  .search-trigger .search-label, .search-trigger .kbd { display: none; }
  .pager { grid-template-columns: minmax(0, 1fr); }
}
`;
}

function buildStaticAppJs() {
  return `(() => {
  const THEME_KEY = "rwiki-color-scheme";
  const metaScheme = document.querySelector('meta[name="color-scheme"]');
  const darkMql = window.matchMedia("(prefers-color-scheme: dark)");
  function getStoredScheme() { try { const v = localStorage.getItem(THEME_KEY); return v === "light" || v === "dark" ? v : null; } catch { return null; } }
  function getResolvedScheme() { return getStoredScheme() ?? (darkMql.matches ? "dark" : "light"); }
  function applySchemeMeta(stored) { if (metaScheme) metaScheme.content = stored ?? "light dark"; }

  document.getElementById("theme-toggle")?.addEventListener("click", () => {
    const target = getResolvedScheme() === "dark" ? "light" : "dark";
    const sys = darkMql.matches ? "dark" : "light";
    let nextStored = null;
    if (target !== sys) { nextStored = target; try { localStorage.setItem(THEME_KEY, target); } catch {} }
    else { try { localStorage.removeItem(THEME_KEY); } catch {} }
    applySchemeMeta(nextStored);
    void renderMermaidDiagrams();
  });
  window.addEventListener("storage", (e) => { if (e.key === THEME_KEY) { applySchemeMeta(getStoredScheme()); void renderMermaidDiagrams(); } });
  darkMql.addEventListener("change", () => { if (!getStoredScheme()) void renderMermaidDiagrams(); });

  const filterInput = document.getElementById("sidebar-filter");
  filterInput?.addEventListener("input", () => {
    const q = filterInput.value.trim().toLowerCase();
    const nav = document.getElementById("desktop-nav");
    if (!nav) return;
    nav.querySelectorAll("a.nav-link").forEach((a) => {
      a.style.display = !q || (a.textContent || "").toLowerCase().includes(q) ? "" : "none";
    });
    nav.querySelectorAll("details.nav-group").forEach((g) => {
      if (!q) { g.style.display = ""; return; }
      const any = Array.from(g.querySelectorAll("a.nav-link")).some((a) => a.style.display !== "none");
      g.style.display = any ? "" : "none";
      if (any) g.open = true;
    });
  });

  document.querySelectorAll("[data-copy-code]").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const code = btn.closest(".code-block")?.querySelector("pre code")?.textContent ?? "";
      if (!code) return;
      try {
        await navigator.clipboard.writeText(code);
        const orig = btn.textContent;
        btn.textContent = "已复制";
        setTimeout(() => { btn.textContent = orig; }, 1600);
      } catch {}
    });
  });

  const tocLinks = Array.from(document.querySelectorAll(".toc-item a"));
  if (tocLinks.length > 0 && "IntersectionObserver" in window) {
    const linkById = new Map(tocLinks.map((a) => [(a.getAttribute("href") || "").slice(1), a]));
    const obs = new IntersectionObserver((entries) => {
      const vis = entries.filter((e) => e.isIntersecting).sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top);
      if (vis.length > 0) {
        tocLinks.forEach((a) => a.classList.remove("is-active"));
        linkById.get(vis[0].target.id)?.classList.add("is-active");
      }
    }, { rootMargin: "-64px 0px -72% 0px", threshold: 0 });
    tocLinks.forEach((a) => { const el = document.getElementById((a.getAttribute("href") || "").slice(1)); if (el) obs.observe(el); });
  }

  const searchDialog = document.getElementById("search-dialog");
  const searchInput = document.getElementById("search-input");
  const searchResults = document.getElementById("search-results");
  let selectedIdx = 0;

  function openSearch() {
    if (!searchDialog) return;
    if (!searchDialog.open) searchDialog.showModal();
    searchInput?.focus();
    searchInput?.select();
    renderSearch(searchInput?.value ?? "");
  }
  document.getElementById("search-open")?.addEventListener("click", openSearch);
  document.getElementById("search-close")?.addEventListener("click", () => searchDialog?.close());
  if (searchDialog && !("closedBy" in HTMLDialogElement.prototype)) {
    searchDialog.addEventListener("click", (ev) => {
      if (ev.target !== searchDialog) return;
      const r = searchDialog.getBoundingClientRect();
      if (!(r.top <= ev.clientY && ev.clientY <= r.top + r.height && r.left <= ev.clientX && ev.clientX <= r.left + r.width)) searchDialog.close();
    });
  }
  document.addEventListener("keydown", (ev) => {
    if ((ev.metaKey || ev.ctrlKey) && ev.key.toLowerCase() === "k") { ev.preventDefault(); openSearch(); }
    else if (ev.key === "/" && !ev.metaKey && !ev.ctrlKey && !ev.altKey && !(document.activeElement instanceof HTMLInputElement) && !(document.activeElement instanceof HTMLTextAreaElement)) { ev.preventDefault(); openSearch(); }
  });

  function renderSearch(query) {
    if (!searchResults) return;
    const docs = Array.isArray(window.__RWIKI_SEARCH_INDEX__) ? window.__RWIKI_SEARCH_INDEX__ : [];
    const terms = query.trim().toLowerCase().split(/\\s+/).filter(Boolean);
    const hits = terms.length === 0 ? docs.slice(0, 10) : docs.map((d) => {
      const hay = [d.title, (d.headings || []).join(" "), (d.tags || []).join(" "), d.summary, d.text].map((x) => (x || "").toLowerCase());
      const weights = [12, 6, 5, 4, 2];
      let score = 0;
      for (const t of terms) {
        let ok = false;
        hay.forEach((h, i) => { if (h.includes(t)) { score += weights[i]; ok = true; } });
        if (!ok) return { d, score: 0 };
      }
      return { d, score };
    }).filter((x) => x.score > 0).sort((a, b) => b.score - a.score).slice(0, 16).map((x) => x.d);

    selectedIdx = 0;
    searchResults.innerHTML = "";
    if (hits.length === 0) { searchResults.innerHTML = '<div class="search-empty">未找到匹配的文档条目</div>'; return; }
    hits.forEach((doc, idx) => {
      const a = document.createElement("a");
      a.className = "search-hit" + (idx === 0 ? " is-selected" : "");
      a.href = doc.href;
      const t = document.createElement("div"); t.className = "search-hit-title"; t.textContent = doc.title;
      const m = document.createElement("div"); m.className = "search-hit-meta"; m.textContent = doc.id + (doc.kind ? " · " + doc.kind : "");
      const s = document.createElement("div"); s.className = "search-hit-snippet"; s.textContent = (doc.summary || doc.text || "").slice(0, 140);
      a.append(t, m, s);
      searchResults.appendChild(a);
    });
  }
  searchInput?.addEventListener("input", () => renderSearch(searchInput.value));
  searchInput?.addEventListener("keydown", (ev) => {
    const links = Array.from(searchResults?.querySelectorAll(".search-hit") ?? []);
    if (!links.length) return;
    if (ev.key === "ArrowDown") { ev.preventDefault(); selectedIdx = (selectedIdx + 1) % links.length; }
    else if (ev.key === "ArrowUp") { ev.preventDefault(); selectedIdx = (selectedIdx - 1 + links.length) % links.length; }
    else if (ev.key === "Enter") { ev.preventDefault(); links[selectedIdx]?.click(); return; }
    else return;
    links.forEach((el, i) => el.classList.toggle("is-selected", i === selectedIdx));
    links[selectedIdx]?.scrollIntoView({ block: "nearest" });
  });

  const drawer = document.getElementById("mobile-drawer");
  const drawerOpen = document.getElementById("drawer-open");
  const drawerClose = document.getElementById("drawer-close");
  const scroller = drawer?.querySelector(".Drawer-scroller");
  const sheet = drawer?.querySelector(".Drawer-sheet");
  if (drawer && drawerOpen && drawerClose && scroller && sheet) {
    const openDrawer = async () => {
      drawer.showModal();
      if (!CSS.supports("scroll-initial-target", "nearest")) {
        scroller.scrollTo({ left: scroller.offsetWidth, behavior: "instant" });
        await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
      }
      scroller.scrollTo({ left: 0, behavior: "auto" });
    };
    const closeDrawer = () => scroller.scrollTo({ left: scroller.offsetWidth, behavior: "auto" });
    if (!CSS.supports("animation-timeline: scroll()")) {
      scroller.addEventListener("scroll", () => {
        const ratio = Math.max(0, Math.min(1, 1 - scroller.scrollLeft / (sheet.offsetWidth || 1)));
        drawer.style.setProperty("--drawer-backdrop", String(ratio));
      });
    }
    const threshold = Math.min(0.05, 1 / Math.max(window.innerWidth, 320));
    new IntersectionObserver((entries) => {
      const e = entries[entries.length - 1];
      if (!e) return;
      if (e.intersectionRatio < threshold && drawer.open) { drawer.close(); drawerOpen.setAttribute("aria-expanded", "false"); }
      if (e.intersectionRatio === 1) drawerOpen.setAttribute("aria-expanded", "true");
    }, { root: drawer, threshold: [threshold, 1] }).observe(sheet);
    drawerOpen.addEventListener("click", openDrawer);
    drawerClose.addEventListener("click", closeDrawer);
    drawer.addEventListener("click", (e) => { if (!sheet.contains(e.target)) closeDrawer(); });
    drawer.addEventListener("cancel", (e) => { if (e.cancelable) { e.preventDefault(); closeDrawer(); } });
  }

  let mermaidModPromise = null;
  let seq = 0;
  async function renderMermaidDiagrams() {
    const blocks = Array.from(document.querySelectorAll(".mermaid-card"));
    if (!blocks.length) return;
    for (const card of blocks) {
      if (!card.dataset.mermaidSrc) {
        const pre = card.querySelector("pre.mermaid");
        if (pre) card.dataset.mermaidSrc = pre.textContent ?? "";
      }
    }
    try {
      if (!mermaidModPromise) mermaidModPromise = import("https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.esm.min.mjs");
      const mod = await mermaidModPromise;
      const mermaid = mod.default ?? mod;
      mermaid.initialize({ startOnLoad: false, theme: getResolvedScheme() === "dark" ? "dark" : "default", securityLevel: "strict", fontFamily: "inherit" });
      for (const card of blocks) {
        const src = card.dataset.mermaidSrc;
        if (!src) continue;
        try {
          seq += 1;
          const { svg } = await mermaid.render("rwiki-mmd-" + seq, src);
          const pre = card.querySelector("pre.mermaid");
          let container = card.querySelector(".mermaid-rendered");
          if (!container) { container = document.createElement("div"); container.className = "mermaid-rendered"; card.appendChild(container); }
          container.innerHTML = svg;
          if (pre) pre.style.display = "none";
        } catch {}
      }
    } catch {}
  }
  void renderMermaidDiagrams();
})();
`;
}

function renderHtmlPage(p) {
  const repoHref = p.ownerRepo ? `https://github.com/${p.ownerRepo}` : "";
  const kindLabel = KIND_LABELS_ZH[p.entry.kind] ?? p.entry.kind;
  const pageTitle = `${p.entry.title} · ${p.repoName} Wiki`;
  const tocHtml = p.headings.length
    ? `<aside class="toc" aria-label="本页目录"><div class="toc-title">本页目录</div><ul class="toc-list">${p.headings.map((h) => `<li class="toc-item lvl-${h.level}"><a href="#${escapeHtml(h.id)}">${escapeHtml(h.text)}</a></li>`).join("")}</ul></aside>`
    : `<aside class="toc" aria-hidden="true"></aside>`;
  const tagsHtml = p.entry.tags.length ? `<div class="tag-row">${p.entry.tags.map((t) => `<span class="tag-chip">#${escapeHtml(t)}</span>`).join("")}</div>` : "";
  const relatedHtml = p.relatedEntries.length
    ? `<section class="related-box"><h3>相关文档</h3><div class="related-grid">${p.relatedEntries.map((r) => `<a class="related-card" href="${escapeHtml(r.href)}">${escapeHtml(r.title)}</a>`).join("")}</div></section>`
    : "";
  const pagerHtml =
    p.prevEntry || p.nextEntry
      ? `<nav class="pager" aria-label="相邻页面">${p.prevEntry ? `<a class="pager-card prev" href="${escapeHtml(p.prevEntry.href)}"><span class="pager-label">← 上一篇</span><span class="pager-title">${escapeHtml(p.prevEntry.title)}</span></a>` : "<div></div>"}${p.nextEntry ? `<a class="pager-card next" href="${escapeHtml(p.nextEntry.href)}"><span class="pager-label">下一篇 →</span><span class="pager-title">${escapeHtml(p.nextEntry.title)}</span></a>` : "<div></div>"}</nav>`
      : "";

  return `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <meta name="color-scheme" content="light dark" />
  <script>try{const s=localStorage.getItem("rwiki-color-scheme");if(s==="light"||s==="dark")document.querySelector('meta[name="color-scheme"]').content=s;}catch{}</script>
  <title>${escapeHtml(pageTitle)}</title>
  <meta name="description" content="${escapeHtml(p.entry.summary || pageTitle)}" />
  <link rel="stylesheet" href="assets/style.css" />
</head>
<body>
  <header class="site-header">
    <div class="header-left">
      <button type="button" id="drawer-open" class="icon-btn menu-btn" aria-label="打开文档导航" aria-expanded="false" aria-controls="mobile-drawer">☰</button>
      <a class="brand" href="index.html"><span>${escapeHtml(p.repoName)}</span><span class="brand-badge">Wiki · ${p.totalPages}</span></a>
    </div>
    <div class="header-right">
      <button type="button" id="search-open" class="icon-btn search-trigger" aria-label="搜索 Wiki 文档"><span class="search-label">搜索文档...</span><span class="kbd">⌘K</span></button>
      ${repoHref ? `<a class="icon-btn" href="${escapeHtml(repoHref)}" target="_blank" rel="noopener noreferrer">GitHub ↗</a>` : ""}
      <button type="button" id="theme-toggle" class="icon-btn theme-toggle" title="切换浅色/深色主题"><span class="icon-to-dark" aria-hidden="true">☾</span><span class="icon-to-dark sr-only">切换到深色主题</span><span class="icon-to-light" aria-hidden="true">☀</span><span class="icon-to-light sr-only">切换到浅色主题</span></button>
    </div>
  </header>
  <div class="layout-shell">
    <aside class="sidebar" aria-label="文档目录">
      <input id="sidebar-filter" class="sidebar-filter" type="search" placeholder="筛选目录..." aria-label="筛选侧边栏目录" />
      <nav id="desktop-nav" class="nav-tree">${p.navHtml}</nav>
    </aside>
    <main class="content-wrap">
      <article>
        <div class="doc-meta-top"><span class="kind-pill">${escapeHtml(kindLabel)}</span><span>${escapeHtml(p.entry.id)}</span>${p.entry.originAt ? `<span>· 更新于 ${escapeHtml(p.entry.originAt.slice(0, 10))}</span>` : ""}</div>
        <h1 class="doc-title">${escapeHtml(p.entry.title)}</h1>
        ${p.entry.summary ? `<p class="doc-summary">${escapeHtml(p.entry.summary)}</p>` : ""}
        <div class="prose">${p.bodyHtml}</div>
        ${tagsHtml}${relatedHtml}${pagerHtml}
      </article>
      <footer class="site-footer">
        <span>由 RepoWiki 自动生成 · ${repoHref ? `<a href="${escapeHtml(repoHref)}" target="_blank" rel="noopener noreferrer">${escapeHtml(p.ownerRepo)}</a>` : escapeHtml(p.repoName)} (${escapeHtml(p.branch)} @ <code>${escapeHtml(p.shortSha)}</code>)</span>
        <span>发布时间：${escapeHtml(p.syncedAt)}</span>
      </footer>
    </main>
    ${tocHtml}
  </div>
  <dialog id="mobile-drawer" class="Drawer" aria-label="移动端文档导航">
    <div class="Drawer-scroller"><nav class="Drawer-sheet"><div class="Drawer-head"><span>${escapeHtml(p.repoName)} Wiki</span><button type="button" id="drawer-close" class="icon-btn" aria-label="关闭导航" autofocus>✕</button></div><div class="nav-tree">${p.navHtml}</div></nav></div>
  </dialog>
  <dialog id="search-dialog" class="SearchDialog" closedby="any" aria-label="全文搜索 Wiki">
    <div class="search-shell">
      <div class="search-head"><input id="search-input" class="search-input" type="search" placeholder="搜索标题、标签、正文关键词..." autocomplete="off" /><button type="button" id="search-close" class="icon-btn" aria-label="关闭搜索">Esc</button></div>
      <div id="search-results" class="search-results" role="region" aria-live="polite"></div>
    </div>
  </dialog>
  <script defer src="assets/search-index.js"></script>
  <script defer src="assets/app.js"></script>
</body>
</html>
`;
}

async function renderSite({ rootPath, outDir, ownerRepo, branch, repoName, headSha }) {
  const knowledgeDir = path.join(rootPath, ".rwiki", "knowledge");
  const lsFiles = await runCmd("git", rootPath, ["ls-files"], 8_000);
  const knownFiles = new Set(lsFiles.ok ? lsFiles.stdout.split("\n").map((s) => s.trim()).filter(Boolean) : []);

  const entries = [];
  async function walk(dir, prefix, depth) {
    if (depth > 6) return;
    let items;
    try { items = await fs.readdir(dir, { withFileTypes: true }); } catch { return; }
    for (const item of items) {
      if (item.isSymbolicLink()) continue;
      const full = path.join(dir, item.name);
      if (item.isDirectory()) await walk(full, prefix ? `${prefix}/${item.name}` : item.name, depth + 1);
      else if (item.isFile() && item.name.endsWith(".md")) {
        const rel = prefix ? `${prefix}/${item.name}` : item.name;
        const raw = await fs.readFile(full, "utf8");
        entries.push(parseEntryMarkdown(raw, rel.replace(/\.md$/i, ""), rel));
      }
    }
  }
  await walk(knowledgeDir, "", 0);
  if (entries.length === 0) throw new Error(`未在 ${knowledgeDir} 找到任何 Markdown 条目。`);

  const sorted = sortEntries(entries);
  const home = sorted.find((e) => e.id === "overview") ?? sorted.find((e) => e.id === "architecture") ?? sorted[0];
  const usedSlugs = new Set(["index", "404"]);
  for (const e of sorted) {
    if (e.id === home.id) { e.slug = "index"; e.href = "index.html"; continue; }
    let cand = slugifyEntryId(e.id);
    let n = 2;
    while (usedSlugs.has(cand.toLowerCase())) { cand = `${slugifyEntryId(e.id)}-${n}`; n += 1; }
    usedSlugs.add(cand.toLowerCase());
    e.slug = cand;
    e.href = `${cand}.html`;
  }

  const entriesById = new Map(sorted.map((e) => [e.id, e]));
  const navTree = buildNavTree(sorted);
  const flat = flattenNavEntries(navTree);

  const assetsDir = path.join(outDir, "assets");
  await fs.mkdir(assetsDir, { recursive: true });
  await fs.writeFile(path.join(outDir, ".nojekyll"), "", "utf8");
  await fs.writeFile(path.join(assetsDir, "style.css"), buildStaticCss(), "utf8");
  await fs.writeFile(path.join(assetsDir, "app.js"), buildStaticAppJs(), "utf8");
  await fs.writeFile(
    path.join(outDir, "404.html"),
    `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light dark"><title>404 · ${escapeHtml(repoName)} Wiki</title><link rel="stylesheet" href="assets/style.css"></head><body><main class="content-wrap" style="text-align:center;padding-top:18vh;"><h1 class="doc-title">页面未找到 (404)</h1><p style="color:var(--fg-muted);margin-bottom:24px;">该文档可能已移动或重命名。</p><a class="icon-btn" href="index.html">返回首页</a></main></body></html>`,
    "utf8",
  );

  const shortSha = headSha ? headSha.slice(0, 7) : "local";
  const syncedAt = new Date().toISOString().replace("T", " ").slice(0, 16) + " UTC";
  const searchIndex = [];

  for (let idx = 0; idx < flat.length; idx += 1) {
    const entry = flat[idx];
    const cleanedBody = entry.body.replace(/^#\s+[^\n]+\n+/, (m) => (m.replace(/^#\s+/, "").trim() === entry.title ? "" : m));
    const rendered = renderMarkdownToHtml(cleanedBody, { ownerRepo, branch, knownFiles, entriesById, currentEntryId: entry.id });
    const relatedEntries = entry.related.map((rid) => entriesById.get(rid)).filter((r) => r && r.id !== entry.id);
    const html = renderHtmlPage({
      entry,
      repoName,
      ownerRepo,
      branch,
      shortSha,
      syncedAt,
      totalPages: flat.length,
      navHtml: renderNavHtml(navTree, entry.id),
      bodyHtml: rendered.html,
      headings: rendered.headings,
      relatedEntries,
      prevEntry: idx > 0 ? flat[idx - 1] : null,
      nextEntry: idx + 1 < flat.length ? flat[idx + 1] : null,
    });
    await fs.writeFile(path.join(outDir, entry.href), html, "utf8");
    searchIndex.push({
      id: entry.id,
      href: entry.href,
      title: entry.title,
      summary: entry.summary,
      kind: KIND_LABELS_ZH[entry.kind] ?? entry.kind,
      tags: entry.tags,
      headings: rendered.headings.map((h) => h.text),
      text: stripMarkdownToPlainText(entry.body).slice(0, 2600),
    });
  }

  const indexJson = JSON.stringify(searchIndex);
  await fs.writeFile(path.join(assetsDir, "search-index.json"), indexJson, "utf8");
  await fs.writeFile(path.join(assetsDir, "search-index.js"), `window.__RWIKI_SEARCH_INDEX__=${indexJson.replace(/</g, "\\u003c")};\n`, "utf8");
  return { pages: flat.length };
}

async function copyDirContents(srcDir, dstDir) {
  await fs.mkdir(dstDir, { recursive: true });
  for (const item of await fs.readdir(srcDir, { withFileTypes: true })) {
    const src = path.join(srcDir, item.name);
    const dst = path.join(dstDir, item.name);
    if (item.isDirectory()) await copyDirContents(src, dst);
    else if (item.isFile()) await fs.copyFile(src, dst);
  }
}

async function clearDirExceptGit(dir) {
  for (const item of await fs.readdir(dir, { withFileTypes: true })) {
    if (item.name === ".git") continue;
    await fs.rm(path.join(dir, item.name), { recursive: true, force: true });
  }
}

function parseCliArgs(argv) {
  const opts = { repoPath: process.cwd(), branch: "gh-pages", dryRunDir: null, skipApi: false, help: false };
  for (let i = 0; i < argv.length; i += 1) {
    const a = argv[i];
    if (a === "-h" || a === "--help") opts.help = true;
    else if (a === "--branch" && argv[i + 1]) { opts.branch = argv[i + 1]; i += 1; }
    else if (a === "--dry-run" && argv[i + 1]) { opts.dryRunDir = argv[i + 1]; i += 1; }
    else if (a === "--no-api") opts.skipApi = true;
    else if (!a.startsWith("-")) opts.repoPath = path.resolve(a);
  }
  return opts;
}

async function main() {
  const opts = parseCliArgs(process.argv.slice(2));
  if (opts.help) {
    console.log("Usage: publish-github-pages.mjs [repoPath] [--branch gh-pages] [--dry-run <outDir>] [--no-api]");
    return;
  }

  const rootPath = path.resolve(opts.repoPath);
  const pagesBranch = sanitizeBranchName(opts.branch) || "gh-pages";

  const [remoteRes, originHeadRes, curBranchRes, headRes] = await Promise.all([
    runCmd("git", rootPath, ["remote", "get-url", "origin"], 5_000),
    runCmd("git", rootPath, ["symbolic-ref", "--short", "refs/remotes/origin/HEAD"], 5_000),
    runCmd("git", rootPath, ["rev-parse", "--abbrev-ref", "HEAD"], 5_000),
    runCmd("git", rootPath, ["rev-parse", "HEAD"], 5_000),
  ]);

  const remoteUrl = remoteRes.ok ? remoteRes.stdout : "";
  const parsed = parseGithubRemoteUrl(remoteUrl);
  const defaultBranch =
    sanitizeBranchName(originHeadRes.ok ? originHeadRes.stdout.replace(/^origin\//, "") : "") ||
    sanitizeBranchName(curBranchRes.ok ? curBranchRes.stdout : "") ||
    "main";
  const headSha = headRes.ok ? headRes.stdout : "";
  const ownerRepo = parsed?.ownerRepo || "";
  const repoName = ownerRepo ? ownerRepo.split("/")[1] : path.basename(rootPath);

  if (opts.dryRunDir) {
    const outDir = path.resolve(opts.dryRunDir);
    await fs.rm(outDir, { recursive: true, force: true });
    await fs.mkdir(outDir, { recursive: true });
    const res = await renderSite({ rootPath, outDir, ownerRepo, branch: defaultBranch, repoName, headSha });
    console.log(`[dry-run] Rendered ${res.pages} Wiki pages -> ${outDir}`);
    return;
  }

  if (!parsed) {
    console.error("Error: origin remote is not a GitHub repository:", remoteUrl || "(none)");
    process.exit(1);
  }

  const tmpRoot = await fs.mkdtemp(path.join(os.tmpdir(), "rwiki-gh-pages-cli-"));
  const buildDir = path.join(tmpRoot, "site");
  const repoDir = path.join(tmpRoot, "repo");

  try {
    await fs.mkdir(buildDir, { recursive: true });
    const { pages } = await renderSite({ rootPath, outDir: buildDir, ownerRepo, branch: defaultBranch, repoName, headSha });
    console.log(`Rendered ${pages} static Wiki pages for ${ownerRepo}.`);

    const lsRemote = await runCmd("git", rootPath, ["ls-remote", "--heads", remoteUrl, pagesBranch], 15_000);
    await fs.mkdir(repoDir, { recursive: true });
    if (lsRemote.ok && lsRemote.stdout.trim()) {
      const cloneRes = await runCmd("git", repoDir, ["clone", "--depth", "1", "--single-branch", "--branch", pagesBranch, remoteUrl, "."], 45_000);
      if (!cloneRes.ok) throw new Error(`Failed to clone ${pagesBranch}: ${cloneRes.stderr || cloneRes.stdout}`);
      await clearDirExceptGit(repoDir);
    } else {
      await runCmd("git", repoDir, ["init"], 8_000);
      await runCmd("git", repoDir, ["checkout", "-b", pagesBranch], 8_000);
      await runCmd("git", repoDir, ["remote", "add", "origin", remoteUrl], 8_000);
    }

    await copyDirContents(buildDir, repoDir);
    const statusRes = await runCmd("git", repoDir, ["status", "--porcelain"], 8_000);
    if (statusRes.stdout.trim()) {
      const userName = (await runCmd("git", rootPath, ["config", "user.name"], 5_000)).stdout || "RepoWiki Bot";
      const userEmail = (await runCmd("git", rootPath, ["config", "user.email"], 5_000)).stdout || "repowiki@users.noreply.github.com";
      await runCmd("git", repoDir, ["config", "user.name", userName], 5_000);
      await runCmd("git", repoDir, ["config", "user.email", userEmail], 5_000);
      await runCmd("git", repoDir, ["add", "-A"], 15_000);
      const commitRes = await runCmd("git", repoDir, ["commit", "-m", `docs(pages): publish ${pages} RepoWiki pages (${headSha.slice(0, 7) || "local"})`], 20_000);
      if (!commitRes.ok) throw new Error(`Commit failed: ${commitRes.stderr || commitRes.stdout}`);
      const pushRes = await runCmd("git", repoDir, ["push", "origin", `HEAD:${pagesBranch}`], 60_000);
      if (!pushRes.ok) throw new Error(`Push to ${pagesBranch} failed: ${pushRes.stderr || pushRes.stdout}`);
      console.log(`Pushed ${pages} pages to origin/${pagesBranch}.`);
    } else {
      console.log(`Branch origin/${pagesBranch} is already up to date.`);
    }

    let finalUrl = deriveExpectedPagesUrl(ownerRepo, parsed.host);
    if (!opts.skipApi) {
      const checkRes = await runCmd("gh", rootPath, ["api", `repos/${ownerRepo}/pages`], 10_000);
      if (checkRes.ok) {
        try {
          const data = JSON.parse(checkRes.stdout);
          if (data.html_url) finalUrl = data.html_url;
        } catch {}
        console.log(`GitHub Pages already active -> ${finalUrl}`);
      } else {
        const createRes = await runCmd(
          "gh",
          rootPath,
          ["api", "-X", "POST", `repos/${ownerRepo}/pages`, "-f", "build_type=legacy", "-f", `source[branch]=${pagesBranch}`, "-f", "source[path]=/"],
          20_000,
        );
        if (createRes.ok) {
          try {
            const data = JSON.parse(createRes.stdout);
            if (data.html_url) finalUrl = data.html_url;
          } catch {}
          console.log(`GitHub Pages enabled automatically via API -> ${finalUrl}`);
        } else {
          console.warn(`Warning: ${pagesBranch} pushed, but enabling Pages via gh api failed: ${createRes.stderr || createRes.stdout}`);
          console.warn(`Expected URL once enabled in Settings -> Pages: ${finalUrl}`);
        }
      }
    }
    console.log(`LIVE_URL=${finalUrl}`);
  } finally {
    await fs.rm(tmpRoot, { recursive: true, force: true }).catch(() => {});
  }
}

main().catch((err) => {
  console.error(err instanceof Error ? err.message : String(err));
  process.exit(1);
});
