package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Task is one eval task, read from evals/tasks/<id>/task.json.
type Task struct {
	ID         string   `json:"id"`
	Lang       string   `json:"lang"` // go or python
	Kind       string   `json:"kind"` // feature, bug, refactor or ambiguous
	Fixture    string   `json:"fixture"`
	Base       string   `json:"base"`
	Task       string   `json:"task"`
	Checks     []string `json:"checks"`
	Review     bool     `json:"review"`
	TimeoutMin int      `json:"timeout_min"`
}

var (
	langs = map[string]bool{"go": true, "python": true}
	kinds = map[string]bool{"feature": true, "bug": true, "refactor": true, "ambiguous": true}
)

// LoadTasks reads and checks every task under root/evals/tasks, sorted by id.
// Fixture paths are relative to root.
func LoadTasks(root string) ([]Task, error) {
	paths, err := filepath.Glob(filepath.Join(root, "evals", "tasks", "*", "task.json"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no tasks in %s", filepath.Join(root, "evals", "tasks"))
	}
	var tasks []Task
	for _, p := range paths {
		t, err := loadTask(root, p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		tasks = append(tasks, t)
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID < tasks[j].ID })
	return tasks, nil
}

func loadTask(root, path string) (Task, error) {
	var t Task
	b, err := os.ReadFile(path)
	if err != nil {
		return t, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		return t, err
	}
	var bad []string
	if t.ID != filepath.Base(filepath.Dir(path)) {
		bad = append(bad, fmt.Sprintf("id %q isn't its dir's name", t.ID))
	}
	if !langs[t.Lang] {
		bad = append(bad, fmt.Sprintf("lang %q isn't go or python", t.Lang))
	}
	if !kinds[t.Kind] {
		bad = append(bad, fmt.Sprintf("kind %q isn't feature, bug, refactor or ambiguous", t.Kind))
	}
	if _, err := os.Stat(filepath.Join(root, t.Fixture)); t.Fixture == "" || err != nil {
		bad = append(bad, fmt.Sprintf("fixture %q isn't there", t.Fixture))
	}
	if strings.TrimSpace(t.Base) == "" {
		bad = append(bad, "no base")
	}
	if strings.TrimSpace(t.Task) == "" {
		bad = append(bad, "no task")
	}
	if len(t.Checks) == 0 {
		bad = append(bad, "no checks")
	}
	if t.TimeoutMin <= 0 {
		bad = append(bad, "timeout_min must be above 0")
	}
	if len(bad) > 0 {
		return t, fmt.Errorf("%s", strings.Join(bad, ", "))
	}
	return t, nil
}
