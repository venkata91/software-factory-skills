package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeAK logs each call to $AK_LOG, one call per line with its args joined
// by tabs and newlines escaped, and prints $AK_SCORECARD for scorecard.
const fakeAK = `#!/bin/sh
{ first=1; for a in "$@"; do
    if [ $first = 1 ]; then first=0; else printf '\t'; fi
    printf '%s' "$a" | tr '\n' '|'
  done; printf '\n'; } >> "$AK_LOG"
case "$1" in
  scorecard) cat "$AK_SCORECARD" ;;
  submit)
    [ -n "$AK_SUBMIT_FAIL" ] && { echo refused >&2; exit 1; }
    if [ -n "$AK_SUBMIT_FAIL_AFTER" ]; then
      n=$(cat "$AK_LOG.n" 2>/dev/null || echo 0); n=$((n+1)); echo $n > "$AK_LOG.n"
      [ $n -gt "$AK_SUBMIT_FAIL_AFTER" ] && { echo refused >&2; exit 1; }
    fi
    echo "l$$ queued" ;;
  *) echo "unexpected $1" >&2; exit 2 ;;
esac
`

type fake struct {
	dir, ak, log, scorecard string
}

func newFake(t *testing.T, scorecard string) *fake {
	t.Helper()
	dir := t.TempDir()
	f := &fake{dir: dir, ak: filepath.Join(dir, "ak"), log: filepath.Join(dir, "log"), scorecard: filepath.Join(dir, "sc.json")}
	if err := os.WriteFile(f.ak, []byte(fakeAK), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.scorecard, []byte(scorecard), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AK_LOG", f.log)
	t.Setenv("AK_SCORECARD", f.scorecard)
	return f
}

func (f *fake) calls(t *testing.T) [][]string {
	t.Helper()
	b, err := os.ReadFile(f.log)
	if os.IsNotExist(err) {
		return nil
	} else if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		out = append(out, strings.Split(l, "\t"))
	}
	return out
}

// skillsRepo is a skills repo checkout with the worker skills on disk.
func skillsRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, s := range []string{"implement", "pr-fix", "validate", "diagnosing-bugs", "simplify"} {
		if err := os.MkdirAll(filepath.Join(dir, "plugins/factory-worker/skills", s), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func cfg(f *fake, repo string, now time.Time) config {
	return config{AK: f.ak, Repo: repo, Mark: filepath.Join(repo, ".mine-mark"), Now: func() time.Time { return now },
		Out: &bytes.Buffer{}}
}

var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func readState(t *testing.T, repo string) state {
	t.Helper()
	var st state
	b, err := os.ReadFile(filepath.Join(repo, ".mine-mark"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &st); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	return st
}

func submits(calls [][]string) [][]string {
	var out [][]string
	for _, c := range calls {
		if c[0] == "submit" {
			out = append(out, c)
		}
	}
	return out
}

func TestNoFailuresSubmitsNothingAndAdvancesTheMark(t *testing.T) {
	f := newFake(t, `{"since":"","rows":[],"failures":[]}`)
	repo := skillsRepo(t)
	if err := mine(cfg(f, repo, now)); err != nil {
		t.Fatal(err)
	}
	calls := f.calls(t)
	if len(calls) != 1 || strings.Join(calls[0], " ") != "scorecard -json -failures" {
		t.Fatalf("calls %q", calls)
	}
	if st := readState(t, repo); st.Mark != "2026-12-01T09:00:00Z" {
		t.Fatalf("mark %q", st.Mark)
	}

	// The next run looks back a week before the mark, since the kernel
	// filters on when a lane was created and an older lane can fail later.
	if err := mine(cfg(f, repo, now.Add(24*time.Hour))); err != nil {
		t.Fatal(err)
	}
	calls = f.calls(t)
	if got := strings.Join(calls[1], " "); got != "scorecard -json -failures -since 2026-11-24T09:00:00Z" {
		t.Fatalf("second run: %q", got)
	}
}

func TestAnOldMarkFileStillWorks(t *testing.T) {
	f := newFake(t, `{"failures":[]}`)
	repo := skillsRepo(t)
	if err := os.WriteFile(filepath.Join(repo, ".mine-mark"), []byte("2026-12-01T09:00:00Z\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := mine(cfg(f, repo, now)); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.calls(t)[0], " "); got != "scorecard -json -failures -since 2026-11-24T09:00:00Z" {
		t.Fatalf("%q", got)
	}
}

func TestProcessedFailuresAreNotSubmittedAgain(t *testing.T) {
	f := newFake(t, twoGroups)
	repo := skillsRepo(t)
	if err := mine(cfg(f, repo, now)); err != nil {
		t.Fatal(err)
	}
	if n := len(submits(f.calls(t))); n != 2 {
		t.Fatalf("first run: %d submits", n)
	}
	// The same failures come back in the lookback window.
	if err := mine(cfg(f, repo, now.Add(24*time.Hour))); err != nil {
		t.Fatal(err)
	}
	if n := len(submits(f.calls(t))); n != 2 {
		t.Fatalf("the second run submitted again: %d submits in all", n)
	}
	if st := readState(t, repo); st.Mark != "2026-12-02T09:00:00Z" {
		t.Fatalf("mark %q", st.Mark)
	}
}

func TestARetryAfterAFailedSubmitSendsOnlyTheRest(t *testing.T) {
	f := newFake(t, twoGroups)
	repo := skillsRepo(t)
	t.Setenv("AK_SUBMIT_FAIL_AFTER", "1")
	if err := mine(cfg(f, repo, now)); err == nil {
		t.Fatal("want an error")
	}
	st := readState(t, repo)
	if st.Mark != "" || len(st.Submitted) != 1 || st.Submitted[0].Skill != "implement" || st.Submitted[0].Lane == "" ||
		st.Submitted[0].Fingerprint == "" {
		t.Fatalf("state after a failed second submit: %+v", st)
	}
	t.Setenv("AK_SUBMIT_FAIL_AFTER", "")
	if err := mine(cfg(f, repo, now)); err != nil {
		t.Fatal(err)
	}
	all := submits(f.calls(t))
	if len(all) != 3 || !strings.Contains(strings.Join(all[2], " "), "-title mine: pr-fix: 1 lanes") {
		t.Fatalf("submits %q", all)
	}
	if st := readState(t, repo); st.Mark == "" {
		t.Fatal("mark not set after the retry")
	}
}

func TestOneMinerAtATime(t *testing.T) {
	f := newFake(t, twoGroups)
	repo := skillsRepo(t)
	unlock, err := lock(filepath.Join(repo, ".mine-mark"))
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if err := mine(cfg(f, repo, now)); err == nil || !strings.Contains(err.Error(), "another") {
		t.Fatalf("got %v", err)
	}
	if len(f.calls(t)) != 0 {
		t.Fatal("a second miner called ak")
	}
}

const twoGroups = `{"since":"","rows":[],"failures":[
 {"lane":"l1","title":"add a flag","skills":"v0.1.0@abc","first_check":"fail",
  "blocking":["the implement skill said to skip tests, so the new flag has none"]},
 {"lane":"l2","title":"fix ci","skills":"v0.1.0@abc","first_check":"pass",
  "questions":["factory-worker:pr-fix says to rebase, but the base moved: rebase or merge?"],
  "undone_rulings":[{"id":3,"lane_id":"l2","what":"merged main in","why":"pr-fix allows it","cost":"a messy history","undone_at":5}]},
 {"lane":"l3","title":"another flag","skills":"v0.1.0@abc","first_check":"fail",
  "blocking":["same as before: implement skill skipped the test"]},
 {"lane":"l4","title":"mine: simplify: 1 lanes","skills":"v0.1.0@abc","first_check":"fail"}
]}`

func TestGroupsBySkillAndSubmitsOneLaneEach(t *testing.T) {
	f := newFake(t, twoGroups)
	repo := skillsRepo(t)
	c := cfg(f, repo, now)
	c.Since = "2d"
	if err := mine(c); err != nil {
		t.Fatal(err)
	}
	calls := f.calls(t)
	if strings.Join(calls[0], " ") != "scorecard -json -failures -since 2d" {
		t.Fatalf("-since overrides the mark: %q", calls[0])
	}
	var submits [][]string
	for _, call := range calls {
		if strings.Contains(strings.Join(call, " "), "merge ") && call[0] != "submit" {
			t.Errorf("called a merge: %q", call)
		}
		if call[0] == "submit" {
			submits = append(submits, call)
		}
	}
	if len(submits) != 2 {
		t.Fatalf("want two submits, got %q", submits)
	}
	briefs := map[string]string{}
	for _, s := range submits {
		args := strings.Join(s[:len(s)-1], " ")
		if !strings.Contains(args, "-repo "+repo) || !strings.Contains(args, "-deliver pr") {
			t.Errorf("submit args %q", args)
		}
		for i, a := range s {
			if a == "-title" {
				briefs[s[i+1]] = s[len(s)-1]
			}
		}
	}
	impl, fix := briefs["mine: implement: 2 lanes"], briefs["mine: pr-fix: 1 lanes"]
	if impl == "" || fix == "" {
		t.Fatalf("titles %v", briefs)
	}
	for _, want := range []string{"l1", "l3", "the new flag has none", "skipped the test", "first check failed", "evals/tasks"} {
		if !strings.Contains(impl, want) {
			t.Errorf("implement brief lacks %q:\n%s", want, impl)
		}
	}
	for _, want := range []string{"l2", "rebase or merge?", "merged main in", "a messy history"} {
		if !strings.Contains(fix, want) {
			t.Errorf("pr-fix brief lacks %q:\n%s", want, fix)
		}
	}
	if strings.Contains(impl+fix, "l4") {
		t.Error("a mine lane's own failure was mined again")
	}
	if _, err := os.Stat(filepath.Join(repo, ".mine-mark")); err != nil {
		t.Errorf("mark not written: %v", err)
	}
}

func TestUnnamedSkillGoesToUnattributed(t *testing.T) {
	f := newFake(t, `{"failures":[{"lane":"l9","title":"x","skills":"","first_check":"fail"}]}`)
	if err := mine(cfg(f, skillsRepo(t), now)); err != nil {
		t.Fatal(err)
	}
	calls := f.calls(t)
	if len(calls) != 2 || !strings.Contains(strings.Join(calls[1], " "), "-title mine: unattributed: 1 lanes") {
		t.Fatalf("calls %q", calls)
	}
}

func TestAFailedSubmitKeepsTheMark(t *testing.T) {
	f := newFake(t, twoGroups)
	repo := skillsRepo(t)
	t.Setenv("AK_SUBMIT_FAIL", "1")
	if err := mine(cfg(f, repo, now)); err == nil {
		t.Fatal("want an error")
	}
	if b, err := os.ReadFile(filepath.Join(repo, ".mine-mark")); err == nil && strings.Contains(string(b), `"mark"`) {
		t.Fatalf("mark written after a failed submit: %s", b)
	}
}

func TestNewEvidenceOnAMinedLaneIsMined(t *testing.T) {
	f := newFake(t, `{"failures":[{"lane":"l1","title":"x","skills":"","first_check":"fail","blocking":["a.go: old finding"],
		"undone_rulings":[{"id":3,"what":"kept the flag","why":"w","cost":"c"}]}]}`)
	repo := skillsRepo(t)
	if err := mine(cfg(f, repo, now)); err != nil {
		t.Fatal(err)
	}
	// A later review of l1 finds something new, and the user undoes a second
	// ruling. The first check and the old finding were mined already.
	if err := os.WriteFile(f.scorecard, []byte(`{"failures":[{"lane":"l1","title":"x","skills":"","first_check":"fail",
		"blocking":["a.go: old finding","b.go: new finding"],
		"undone_rulings":[{"id":3,"what":"kept the flag","why":"w","cost":"c"},{"id":4,"what":"dropped the test","why":"w","cost":"c"}]}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := mine(cfg(f, repo, now.Add(time.Hour))); err != nil {
		t.Fatal(err)
	}
	all := submits(f.calls(t))
	if len(all) != 2 {
		t.Fatalf("want the new evidence submitted once more: %q", all)
	}
	b := all[1][len(all[1])-1]
	for _, want := range []string{"b.go: new finding", "dropped the test"} {
		if !strings.Contains(b, want) {
			t.Errorf("second brief lacks %q:\n%s", want, b)
		}
	}
	for _, old := range []string{"old finding", "kept the flag", "first check failed"} {
		if strings.Contains(b, old) {
			t.Errorf("second brief repeats %q:\n%s", old, b)
		}
	}
	// And nothing new means nothing more.
	if err := mine(cfg(f, repo, now.Add(2*time.Hour))); err != nil {
		t.Fatal(err)
	}
	if n := len(submits(f.calls(t))); n != 2 {
		t.Fatalf("%d submits after a run with nothing new", n)
	}
}

func TestAWideSinceDoesNotResubmitWhatWasMinedOutsideTheLookback(t *testing.T) {
	f := newFake(t, twoGroups)
	repo := skillsRepo(t)
	for _, day := range []int{0, 30, 31} {
		c := cfg(f, repo, now.Add(time.Duration(day)*24*time.Hour))
		if day > 0 {
			c.Since = "60d"
		}
		if err := mine(c); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(submits(f.calls(t))); n != 2 {
		t.Fatalf("%d submits, want the first run's 2 only", n)
	}
}
