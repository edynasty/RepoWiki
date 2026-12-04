package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	yaml "go.yaml.in/yaml/v3"
)

// Task is one benchmark task. Every field is deterministic input to a run:
// the prompt is identical in both conditions, setup prepares the fixture,
// and grading never calls a model.
type Task struct {
	ID       string `yaml:"id"`
	Category string `yaml:"category"`
	// Mode is "question" (answer-only, the agent runs read-only) or "change"
	// (the agent may edit the fixture and a check command decides).
	Mode    string  `yaml:"mode"`
	Prompt  string  `yaml:"prompt"`
	Setup   Setup   `yaml:"setup"`
	Grading Grading `yaml:"grading"`
}

// Setup prepares the fixture before the run. Commands run in the workspace;
// Patch is a unified diff applied with git apply. Setup files are committed
// (condition A can then remove .repowiki without leaving it in history).
type Setup struct {
	Commands []string `yaml:"commands"`
	Patch    string   `yaml:"patch"`
}

// Grading is the deterministic answer key. All must_mention patterns must
// match, must_not_mention must not match, every must_cite_files path must
// appear in the answer, and a check command (if any) must exit 0.
type Grading struct {
	MustMention    []string `yaml:"must_mention"`
	MustNotMention []string `yaml:"must_not_mention"`
	MustCiteFiles  []string `yaml:"must_cite_files"`
	Check          string   `yaml:"check"`
}

// Categories are the benchmark dimensions; each has at least one task.
var Categories = []string{
	"understanding",
	"architecture",
	"bug_localization",
	"cross_module_change",
	"long_horizon_reuse",
	"stale_knowledge",
	"incremental_update",
	"multi_agent",
	"isolation",
}

func categoryValid(c string) bool {
	for _, k := range Categories {
		if c == k {
			return true
		}
	}
	return false
}

// loadTasks reads one YAML file per task from dir. Field names are strict so
// a typo cannot silently weaken grading.
func loadTasks(dir string) ([]Task, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		if e.IsDir() || e.Name()[0] == '.' {
			continue
		}
		if strings.HasSuffix(e.Name(), ".yaml") || strings.HasSuffix(e.Name(), ".yml") {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(paths)
	var tasks []Task
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		var t Task
		dec := yaml.NewDecoder(strings.NewReader(string(data)))
		dec.KnownFields(true)
		if err := dec.Decode(&t); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		if err := t.validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		tasks = append(tasks, t)
	}
	if len(tasks) == 0 {
		return nil, fmt.Errorf("no task files in %s", dir)
	}
	ids := map[string]bool{}
	for _, t := range tasks {
		if ids[t.ID] {
			return nil, fmt.Errorf("duplicate task id %q", t.ID)
		}
		ids[t.ID] = true
	}
	return tasks, nil
}

func (t *Task) validate() error {
	if t.ID == "" || strings.ContainsAny(t.ID, "/ \t") {
		return fmt.Errorf("task id %q must be non-empty and path-safe", t.ID)
	}
	if !categoryValid(t.Category) {
		return fmt.Errorf("category %q is not one of %s", t.Category, strings.Join(Categories, ", "))
	}
	switch t.Mode {
	case "question", "change":
	case "":
		t.Mode = "question"
	default:
		return fmt.Errorf("mode %q must be question or change", t.Mode)
	}
	if strings.TrimSpace(t.Prompt) == "" {
		return fmt.Errorf("empty prompt")
	}
	// The prompt must not advertise the knowledge tool: discovery through the
	// installed skill (condition B) is part of what is measured.
	for _, bad := range []string{"RepoWiki", ".repowiki", "repowiki skill"} {
		if strings.Contains(t.Prompt, bad) {
			return fmt.Errorf("prompt mentions %q; keep the prompt identical and neutral across conditions", bad)
		}
	}
	if len(t.Grading.MustMention) == 0 && len(t.Grading.MustNotMention) == 0 &&
		len(t.Grading.MustCiteFiles) == 0 && t.Grading.Check == "" {
		return fmt.Errorf("no grading rule")
	}
	for _, pat := range append(append([]string{}, t.Grading.MustMention...), t.Grading.MustNotMention...) {
		if _, err := regexp.Compile(pat); err != nil {
			return fmt.Errorf("bad regex %q: %w", pat, err)
		}
	}
	if t.Grading.Check != "" && t.Mode != "change" {
		return fmt.Errorf("check command needs mode change")
	}
	if t.Mode == "change" && t.Grading.Check == "" {
		return fmt.Errorf("change task without a check command cannot be graded deterministically")
	}
	for _, p := range t.Grading.MustCiteFiles {
		if filepath.IsAbs(p) || strings.Contains(p, "..") {
			return fmt.Errorf("cite path %q must be repo-relative", p)
		}
	}
	return nil
}
