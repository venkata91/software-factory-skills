package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// workerPlugin is the plugin agent-kernel loads into workers. The kernel
// delivers, so nothing in it may push, open PRs, rebase, merge or make worktrees.
const workerPlugin = "factory-worker"

var (
	deliveryRe = regexp.MustCompile(`git push|gh pr\b|gh api|gh repo|git worktree|git rebase|git merge\b`)
	shaRe      = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

type registry struct {
	Skills []entry `json:"skills"`
}

type entry struct {
	Name     string  `json:"name"`
	Plugin   string  `json:"plugin"`
	Job      string  `json:"job"`
	Load     string  `json:"load"`
	Source   *source `json:"source"`
	Modified bool    `json:"modified"`
}

type source struct {
	Repo    string `json:"repo"`
	Path    string `json:"path"`
	Commit  string `json:"commit"`
	License string `json:"license"`
}

type marketplace struct {
	Plugins []struct {
		Name string `json:"name"`
	} `json:"plugins"`
}

// Check returns every rule the repo at root breaks.
func Check(root string) []error {
	var errs []error
	bad := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }

	var reg registry
	if err := readJSON(filepath.Join(root, "registry.json"), &reg); err != nil {
		return []error{err}
	}
	var mkt marketplace
	if err := readJSON(filepath.Join(root, ".claude-plugin", "marketplace.json"), &mkt); err != nil {
		return []error{err}
	}
	plugins := map[string]bool{}
	for _, p := range mkt.Plugins {
		plugins[p.Name] = true
	}

	jobs := map[string]string{}
	registered := map[string]bool{}
	for _, e := range reg.Skills {
		if e.Name == "" {
			bad("registry entry with no name")
			continue
		}
		dir := filepath.ToSlash(filepath.Join("plugins", e.Plugin, "skills", e.Name))
		if registered[dir] {
			bad("%s: listed twice", e.Name)
		}
		registered[dir] = true
		if !plugins[e.Plugin] {
			bad("%s: plugin %q is not in marketplace.json", e.Name, e.Plugin)
		}
		if e.Job == "" {
			bad("%s: no job", e.Name)
		} else if other, ok := jobs[e.Job]; ok {
			bad("job %q is claimed by %s and %s", e.Job, other, e.Name)
		} else {
			jobs[e.Job] = e.Name
		}
		if e.Load != "auto" && e.Load != "typed" {
			bad("%s: load must be auto or typed, not %q", e.Name, e.Load)
		}
		if s := e.Source; s != nil {
			if s.Repo == "" || s.Path == "" || s.License == "" {
				bad("%s: source needs repo, path, commit and license", e.Name)
			}
			if !shaRe.MatchString(s.Commit) {
				bad("%s: source.commit must be a full 40-character sha, not %q", e.Name, s.Commit)
			}
		}
		checkSkillFile(root, dir, e, bad)
	}

	dirs, _ := filepath.Glob(filepath.Join(root, "plugins", "*", "skills", "*"))
	for _, d := range dirs {
		rel, _ := filepath.Rel(root, d)
		if rel = filepath.ToSlash(rel); !registered[rel] {
			bad("%s has no registry entry", rel)
		}
	}

	errs = append(errs, checkDelivery(root)...)
	return errs
}

func checkSkillFile(root, dir string, e entry, bad func(string, ...any)) {
	path := dir + "/SKILL.md"
	body, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		bad("%s: %s is missing", e.Name, path)
		return
	}
	fm := frontmatter(string(body))
	if fm["name"] != e.Name {
		bad("%s: SKILL.md name is %q", e.Name, fm["name"])
	}
	if fm["description"] == "" {
		bad("%s: SKILL.md has no description", e.Name)
	}
	typedFlag := fm["disable-model-invocation"] == "true"
	switch {
	case e.Load == "typed" && !typedFlag:
		bad("%s: load is typed but SKILL.md lacks disable-model-invocation: true", e.Name)
	case e.Load == "auto" && typedFlag:
		bad("%s: SKILL.md has disable-model-invocation: true but load is auto", e.Name)
	}
}

// frontmatter reads the top-level keys between the opening and closing "---".
func frontmatter(body string) map[string]string {
	out := map[string]string{}
	lines := strings.Split(body, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return out
	}
	for _, l := range lines[1:] {
		if strings.TrimSpace(l) == "---" {
			break
		}
		if l == "" || l[0] == ' ' || l[0] == '\t' {
			continue
		}
		if k, v, ok := strings.Cut(l, ":"); ok {
			out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return out
}

func checkDelivery(root string) []error {
	var errs []error
	base := filepath.Join(root, "plugins", workerPlugin)
	_ = filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			errs = append(errs, err)
			return nil
		}
		defer f.Close()
		rel, _ := filepath.Rel(root, p)
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for n := 1; sc.Scan(); n++ {
			if m := deliveryRe.FindString(sc.Text()); m != "" {
				errs = append(errs, fmt.Errorf("%s:%d: worker skills must not deliver (%q)", filepath.ToSlash(rel), n, m))
			}
		}
		return nil
	})
	sort.Slice(errs, func(i, j int) bool { return errs[i].Error() < errs[j].Error() })
	return errs
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
