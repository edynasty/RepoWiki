package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Conditions. A is the negative control, B has the knowledge base and CLI.
const (
	conditionA = "A"
	conditionB = "B"
)

type ruleResult struct {
	Kind   string `json:"kind"` // mention, not_mention, cite, check, agent_exit
	Rule   string `json:"rule"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail,omitempty"`
}

type gradeResult struct {
	Passed      bool         `json:"passed"`
	FailedRules []string     `json:"failed_rules"`
	Rules       []ruleResult `json:"rules"`
}

// gradeAnswer applies the deterministic answer key. A run passes only when
// the agent exited 0, every positive rule holds, no forbidden rule matches,
// and the check command (change tasks) exits 0. The full answer stays in the
// record for manual review.
func gradeAnswer(t Task, answer string, agentExit int, check *checkResult) gradeResult {
	g := gradeResult{Passed: true}
	if agentExit != 0 {
		g.add(ruleResult{Kind: "agent_exit", Rule: fmt.Sprintf("agent exit = %d", agentExit), Passed: false, Detail: "the agent did not finish successfully"})
	}
	answer = strings.TrimSpace(answer)
	for _, pat := range t.Grading.MustMention {
		re, err := regexp.Compile(pat)
		if err != nil {
			g.add(ruleResult{Kind: "mention", Rule: pat, Passed: false, Detail: "bad regex: " + err.Error()})
			continue
		}
		if re.MatchString(answer) {
			g.add(ruleResult{Kind: "mention", Rule: pat, Passed: true})
		} else {
			g.add(ruleResult{Kind: "mention", Rule: pat, Passed: false, Detail: "answer did not match"})
		}
	}
	for _, pat := range t.Grading.MustNotMention {
		re, err := regexp.Compile(pat)
		if err != nil {
			g.add(ruleResult{Kind: "not_mention", Rule: pat, Passed: false, Detail: "bad regex: " + err.Error()})
			continue
		}
		if loc := re.FindString(answer); loc != "" {
			g.add(ruleResult{Kind: "not_mention", Rule: pat, Passed: false, Detail: "forbidden text matched: " + loc})
		} else {
			g.add(ruleResult{Kind: "not_mention", Rule: pat, Passed: true})
		}
	}
	normalized := strings.ToLower(strings.ReplaceAll(answer, "\\", "/"))
	for _, path := range t.Grading.MustCiteFiles {
		needle := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
		if strings.Contains(normalized, needle) {
			g.add(ruleResult{Kind: "cite", Rule: path, Passed: true})
		} else {
			g.add(ruleResult{Kind: "cite", Rule: path, Passed: false, Detail: "path not cited"})
		}
	}
	if t.Grading.Check != "" {
		if check == nil {
			g.add(ruleResult{Kind: "check", Rule: t.Grading.Check, Passed: false, Detail: "check command did not run"})
		} else if check.ExitCode == 0 {
			g.add(ruleResult{Kind: "check", Rule: t.Grading.Check, Passed: true})
		} else {
			g.add(ruleResult{Kind: "check", Rule: t.Grading.Check, Passed: false, Detail: "exit " + fmt.Sprint(check.ExitCode)})
		}
	}
	return g
}

func (g *gradeResult) add(r ruleResult) {
	g.Rules = append(g.Rules, r)
	if !r.Passed {
		g.Passed = false
		g.FailedRules = append(g.FailedRules, r.Kind+":"+r.Rule)
	}
}
