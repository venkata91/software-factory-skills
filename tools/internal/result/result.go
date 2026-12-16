// Package result is the eval result file that tools/eval writes and
// tools/release reads.
package result

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Result is one eval run, saved as evals/results/<label>.json. Pack is the
// git tree of plugins/factory-worker the run loaded, which is what a release
// matches it on.
type Result struct {
	Version string            `json:"version"`
	Commit  string            `json:"commit"`
	Pack    string            `json:"pack"`
	Date    string            `json:"date"` // RFC 3339, UTC
	Tasks   []string          `json:"tasks"`
	Partial bool              `json:"partial,omitempty"` // ran only some of the tasks, so no release counts it
	Harness map[string]*Score `json:"harness"`
}

// SameTasks says whether a and b name the same tasks, in any order.
func SameTasks(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	x, y := append([]string(nil), a...), append([]string(nil), b...)
	sort.Strings(x)
	sort.Strings(y)
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

// Eligible says why no release may count r, or nil when one may.
func (r *Result) Eligible() error {
	if r.Partial {
		return fmt.Errorf("%s is a partial run of only some of the tasks", r.Version)
	}
	var broken []string
	for _, name := range sortedNames(r.Harness) {
		for _, t := range r.Harness[name].Infra {
			broken = append(broken, name+" "+t)
		}
	}
	if len(broken) > 0 {
		return fmt.Errorf("%s had infrastructure failures (%s), so it measured the setup and not the skills", r.Version, strings.Join(broken, ", "))
	}
	return nil
}

func sortedNames(m map[string]*Score) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Score is how one harness did on the tasks. The ratios are nil when there
// is nothing to divide by.
type Score struct {
	Tasks       int      `json:"tasks"`
	Lanes       int      `json:"lanes"`
	Checked     int      `json:"checked"`      // lanes whose checks ran
	FirstPasses int      `json:"first_passes"` // of those, lanes that passed the first time
	Blocking    int      `json:"blocking"`     // blocking review findings
	Questions   int      `json:"questions"`
	Rulings     int      `json:"rulings"`
	Failed      []string `json:"failed"`              // tasks whose lane didn't finish done
	Infra       []string `json:"infra,omitempty"`     // tasks that never got a fair run: setup, the supervisor or ak broke
	NoReview    bool     `json:"no_review,omitempty"` // submitted without a review, so blocking is always 0

	FirstPass        *float64 `json:"first_pass"`
	BlockingPerLane  *float64 `json:"blocking_per_lane"`
	QuestionsPerLane *float64 `json:"questions_per_lane"`
	Date             string   `json:"date,omitempty"` // when this harness ran, if not the result's date
}

// Fill works out the ratios from the counts.
func (s *Score) Fill() {
	s.FirstPass = per(s.FirstPasses, s.Checked)
	s.BlockingPerLane = per(s.Blocking, s.Lanes)
	s.QuestionsPerLane = per(s.Questions, s.Lanes)
	if s.Failed == nil {
		s.Failed = []string{}
	}
	sort.Strings(s.Failed)
	sort.Strings(s.Infra)
}

func per(n, d int) *float64 {
	if d == 0 {
		return nil
	}
	f := float64(n) / float64(d)
	return &f
}

// Load reads one result file.
func Load(path string) (*Result, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(path, b)
}

// Parse reads one result from b, naming it name in errors.
func Parse(path string, b []byte) (*Result, error) {
	var r Result
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if r.Pack == "" || len(r.Harness) == 0 {
		return nil, fmt.Errorf("%s: not an eval result (no pack or no harness)", path)
	}
	for name, s := range r.Harness {
		if s == nil {
			return nil, fmt.Errorf("%s: harness %s has no score", path, name)
		}
		if s.Date == "" {
			s.Date = r.Date
		}
	}
	return &r, nil
}

// LoadDir reads every *.json in dir.
func LoadDir(dir string) ([]*Result, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var out []*Result
	for _, p := range paths {
		r, err := Load(p)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// ForPack merges the complete runs of tasks on pack into one, taking the
// newest run of each harness. Runs that aren't Eligible and runs of other
// tasks don't count. It returns nil when none fits.
func ForPack(rs []*Result, pack string, tasks []string) *Result {
	var out *Result
	for _, r := range rs {
		if r.Pack != pack || r.Eligible() != nil || !SameTasks(r.Tasks, tasks) {
			continue
		}
		if out == nil {
			out = &Result{Version: r.Version, Commit: r.Commit, Pack: r.Pack, Date: r.Date, Tasks: r.Tasks,
				Harness: map[string]*Score{}}
		}
		for name, s := range r.Harness {
			if old := out.Harness[name]; old == nil || s.Date > old.Date {
				out.Harness[name] = s
			}
		}
		if r.Date > out.Date {
			out.Version, out.Commit, out.Date, out.Tasks = r.Version, r.Commit, r.Date, r.Tasks
		}
	}
	return out
}

// CheckWrite says whether Write may save r at path: a run no release may
// count never replaces one it may.
func CheckWrite(path string, r *Result) error {
	old, err := Load(path)
	if err != nil {
		return nil
	}
	if why := r.Eligible(); why != nil && old.Eligible() == nil {
		return fmt.Errorf("%s holds a run a release can count, and this one can't (%v): write it somewhere else", path, why)
	}
	return nil
}

// Write saves r at path, keeping the other harnesses of a result already
// there for the same pack and tasks. It refuses what CheckWrite refuses.
func Write(path string, r *Result) error {
	if err := CheckWrite(path, r); err != nil {
		return err
	}
	if old, err := Load(path); err == nil && old.Pack == r.Pack && old.Partial == r.Partial && SameTasks(old.Tasks, r.Tasks) {
		for name, s := range old.Harness {
			if r.Harness[name] == nil && len(s.Infra) == 0 {
				r.Harness[name] = s
			}
		}
	}
	for _, s := range r.Harness {
		if s.Date == r.Date {
			s.Date = ""
		}
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
