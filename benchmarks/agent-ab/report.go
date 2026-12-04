package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

type cellStats struct {
	attempts  int
	passes    int
	tokens    []float64
	input     []float64
	cached    []float64
	output    []float64
	requests  []float64
	toolCalls []float64
	wall      []float64
}

func (c *cellStats) add(rec *runRecord) {
	c.attempts++
	if rec.Grade.Passed {
		c.passes++
	}
	if rec.Usage.TotalTokens != nil {
		c.tokens = append(c.tokens, float64(*rec.Usage.TotalTokens))
	}
	if rec.Usage.InputTokens != nil {
		c.input = append(c.input, float64(*rec.Usage.InputTokens))
	}
	if rec.Usage.CachedTokens != nil {
		c.cached = append(c.cached, float64(*rec.Usage.CachedTokens))
	}
	if rec.Usage.OutputTokens != nil {
		c.output = append(c.output, float64(*rec.Usage.OutputTokens))
	}
	if rec.Usage.Requests != nil {
		c.requests = append(c.requests, float64(*rec.Usage.Requests))
	}
	if rec.Usage.ToolCalls != nil {
		c.toolCalls = append(c.toolCalls, float64(*rec.Usage.ToolCalls))
	}
	if rec.AgentExitCode != nil {
		c.wall = append(c.wall, rec.WallSeconds)
	}
}

func sumFloat(v []float64) (float64, bool) {
	if len(v) == 0 {
		return 0, false
	}
	var s float64
	for _, x := range v {
		s += x
	}
	return s, true
}

func meanFloat(v []float64) (float64, bool) {
	s, ok := sumFloat(v)
	if !ok {
		return 0, false
	}
	return s / float64(len(v)), true
}

func median(v []float64) (float64, bool) {
	if len(v) == 0 {
		return 0, false
	}
	cp := append([]float64(nil), v...)
	sort.Float64s(cp)
	n := len(cp)
	if n%2 == 1 {
		return cp[n/2], true
	}
	return (cp[n/2-1] + cp[n/2]) / 2, true
}

func fmtNum(v float64, ok bool, unit string) string {
	if !ok {
		return "n/a"
	}
	if unit == "s" {
		return fmt.Sprintf("%.1f", v)
	}
	return fmt.Sprintf("%.0f", v)
}

func fmtDelta(a, b float64, ok bool, unit string) string {
	if !ok {
		return "n/a"
	}
	d := b - a
	if unit == "pp" {
		return fmt.Sprintf("%+.1f", d*100)
	}
	if unit == "s" {
		return fmt.Sprintf("%+.1f", d)
	}
	return fmt.Sprintf("%+.0f", d)
}

// writeSummary renders one markdown summary from the records actually
// produced. Every number is derived from a record; missing metrics are "n/a",
// never zero or an estimate.
func writeSummary(path string, cfg runConfig, tasks []Task, records []*runRecord) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# Agent A/B benchmark summary\n\n")
	fmt.Fprintf(&b, "- fixture: `%s` @ `%s`\n", cfg.RepoRoot, cfg.Commit)
	fmt.Fprintf(&b, "- generated: %s (UTC)\n", time.Now().UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "- conditions: %s; repetitions: %d; agents: %s\n", strings.Join(cfg.Conditions, ", "), cfg.Reps, strings.Join(cfg.Agents, ", "))
	if cfg.Model != "" || cfg.Thinking != "" {
		fmt.Fprintf(&b, "- pinned model: `%s`; thinking: `%s`\n", cfg.Model, cfg.Thinking)
	}
	fmt.Fprintf(&b, "- runs recorded: %d\n\n", len(records))
	fmt.Fprintf(&b, "A = source only (no `.rwiki`, no `rwiki` on PATH, no skill). B = same fixture with `.rwiki` present, `rwiki` on PATH, and the `rwiki` skill installed into an isolated HOME. Prompts are identical.\n\n")
	fmt.Fprintf(&b, "Medians use only the runs where the metric was reported (`n/a` when the agent reported nothing); pass rate counts every attempted run, including failures.\n\n")

	fmt.Fprintf(&b, "## Tasks\n\n| Task | Category | Mode | Condition A pass | Condition B pass |\n|---|---|---|---|---|\n")
	byTask := map[string]*cellStats{}
	for _, rec := range records {
		key := rec.Task + "|" + rec.Condition
		if byTask[key] == nil {
			byTask[key] = &cellStats{}
		}
		byTask[key].add(rec)
	}
	for _, t := range tasks {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", t.ID, t.Category, t.Mode,
			cellText(byTask[t.ID+"|A"]), cellText(byTask[t.ID+"|B"]))
	}

	agents := cfg.Agents
	if len(agents) == 0 {
		agents = []string{"omp"}
	}
	for _, agent := range agents {
		fmt.Fprintf(&b, "\n## Agent `%s`\n\n", agent)
		fmt.Fprintf(&b, "| Category | A pass | B pass | Δ pass (pp) | A tokens | B tokens | Δ tokens | A requests | B requests | Δ requests | A wall s | B wall s | Δ wall s |\n")
		fmt.Fprintf(&b, "|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
		cats := categoryOrder(tasks)
		var allA, allB *cellStats
		for _, cat := range append(cats, "ALL") {
			cell := func(cond string) *cellStats {
				agg := &cellStats{}
				for _, rec := range records {
					if rec.Agent != agent || rec.Condition != cond {
						continue
					}
					if cat != "ALL" && rec.Category != cat {
						continue
					}
					agg.add(rec)
				}
				return agg
			}
			a, bb := cell(conditionA), cell(conditionB)
			if cat == "ALL" {
				allA, allB = a, bb
			}
			aRate, bRate := rate(a), rate(bb)
			at, atOK := median(a.tokens)
			bt, btOK := median(bb.tokens)
			ar, arOK := median(a.requests)
			br, brOK := median(bb.requests)
			aw, awOK := median(a.wall)
			bw, bwOK := median(bb.wall)
			passOK := a.attempts > 0 && bb.attempts > 0
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s |\n",
				cat, cellText(a), cellText(bb), fmtDelta(aRate, bRate, passOK, "pp"),
				fmtNum(at, atOK, ""), fmtNum(bt, btOK, ""), fmtDelta(at, bt, atOK && btOK, ""),
				fmtNum(ar, arOK, ""), fmtNum(br, brOK, ""), fmtDelta(ar, br, arOK && brOK, ""),
				fmtNum(aw, awOK, "s"), fmtNum(bw, bwOK, "s"), fmtDelta(aw, bw, awOK && bwOK, "s"))
		}
		if allA != nil && allB != nil {
			aSumT, aSumTOK := sumFloat(allA.tokens)
			bSumT, bSumTOK := sumFloat(allB.tokens)
			aMeanT, aMeanTOK := meanFloat(allA.tokens)
			bMeanT, bMeanTOK := meanFloat(allB.tokens)
			aSumIn, aSumInOK := sumFloat(allA.input)
			bSumIn, bSumInOK := sumFloat(allB.input)
			aSumOut, aSumOutOK := sumFloat(allA.output)
			bSumOut, bSumOutOK := sumFloat(allB.output)
			aSumReq, aSumReqOK := sumFloat(allA.requests)
			bSumReq, bSumReqOK := sumFloat(allB.requests)
			aSumTool, aSumToolOK := sumFloat(allA.toolCalls)
			bSumTool, bSumToolOK := sumFloat(allB.toolCalls)
			aSumW, aSumWOK := sumFloat(allA.wall)
			bSumW, bSumWOK := sumFloat(allB.wall)
			fmt.Fprintf(&b, "\nALL totals & means (`%s`): total tokens A=%s / B=%s (Δ %s); mean tokens A=%s / B=%s; uncached input A=%s / B=%s; output A=%s / B=%s; inner model requests A=%s / B=%s; tool calls A=%s / B=%s; total wall A=%ss / B=%ss.\n",
				agent,
				fmtNum(aSumT, aSumTOK, ""), fmtNum(bSumT, bSumTOK, ""), fmtDelta(aSumT, bSumT, aSumTOK && bSumTOK, ""),
				fmtNum(aMeanT, aMeanTOK, ""), fmtNum(bMeanT, bMeanTOK, ""),
				fmtNum(aSumIn, aSumInOK, ""), fmtNum(bSumIn, bSumInOK, ""),
				fmtNum(aSumOut, aSumOutOK, ""), fmtNum(bSumOut, bSumOutOK, ""),
				fmtNum(aSumReq, aSumReqOK, ""), fmtNum(bSumReq, bSumReqOK, ""),
				fmtNum(aSumTool, aSumToolOK, ""), fmtNum(bSumTool, bSumToolOK, ""),
				fmtNum(aSumW, aSumWOK, "s"), fmtNum(bSumW, bSumWOK, "s"))
		}
	}

	var errs []string
	for _, rec := range records {
		if rec.Error != "" {
			errs = append(errs, fmt.Sprintf("%s %s rep %d %s: %s", rec.Task, rec.Condition, rec.Repetition, rec.Agent, rec.Error))
		}
	}
	fmt.Fprintf(&b, "\n## Runs with errors\n\n")
	if len(errs) == 0 {
		fmt.Fprintf(&b, "None.\n")
	} else {
		for _, e := range errs {
			fmt.Fprintf(&b, "- %s\n", e)
		}
	}
	fmt.Fprintf(&b, "\nRaw per-run records (including the full answer and failed rules) are in this directory as `<task>-<condition>-<rep>.json`.\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func cellText(c *cellStats) string {
	if c == nil || c.attempts == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%d/%d (%.0f%%)", c.passes, c.attempts, rate(c)*100)
}

func rate(c *cellStats) float64 {
	if c.attempts == 0 {
		return 0
	}
	return float64(c.passes) / float64(c.attempts)
}

func categoryOrder(tasks []Task) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range tasks {
		if !seen[t.Category] {
			seen[t.Category] = true
			out = append(out, t.Category)
		}
	}
	return out
}
