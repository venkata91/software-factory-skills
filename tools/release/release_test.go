package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/venkata91/software-factory-skills/tools/internal/result"
)

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// repo is a skills repo with one commit of the pack.
func repo(t *testing.T) string {
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": "/dev/null", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	dir := t.TempDir()
	run(t, dir, "init", "-q", "-b", "main")
	write(t, dir, "plugins/factory-worker/skills/a/SKILL.md", "one\n")
	commit(t, dir, "pack")
	return dir
}

func write(t *testing.T, dir, path, body string) {
	t.Helper()
	p := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commit(t *testing.T, dir, msg string) {
	run(t, dir, "add", "-A")
	run(t, dir, "commit", "-q", "-m", msg)
}

// addResult commits a result for the pack at HEAD.
func addResult(t *testing.T, dir, label string, s *result.Score) {
	t.Helper()
	s.Fill()
	r := &result.Result{Version: label, Pack: run(t, dir, "rev-parse", "HEAD:plugins/factory-worker"),
		Date: "2026-01-01T00:00:00Z", Harness: map[string]*result.Score{"copilot": s}}
	if err := result.Write(filepath.Join(dir, "evals/results", label+".json"), r); err != nil {
		t.Fatal(err)
	}
	commit(t, dir, "result "+label)
}

func cfg(dir, tag string) config {
	return config{Dir: dir, Tag: tag, Results: "evals/results", Out: &bytes.Buffer{}}
}

func tags(t *testing.T, dir string) string { return run(t, dir, "tag", "-l") }

func TestReleaseRefusesWithoutAResultForHEAD(t *testing.T) {
	dir := repo(t)
	err := release(cfg(dir, "v0.1.0"))
	if err == nil || !strings.Contains(err.Error(), "no eval result") || tags(t, dir) != "" {
		t.Fatalf("got %v, tags %q", err, tags(t, dir))
	}
}

func TestReleaseRefusesBadTagsAndDirtyTrees(t *testing.T) {
	dir := repo(t)
	addResult(t, dir, "a", score())
	if err := release(cfg(dir, "0.1")); err == nil {
		t.Error("bad tag: want an error")
	}
	write(t, dir, "x", "dirty\n")
	if err := release(cfg(dir, "v0.1.0")); err == nil || !strings.Contains(err.Error(), "changes") {
		t.Errorf("dirty tree: got %v", err)
	}
}

func TestReleaseTagsAFirstReleaseAndMatchesResultsByPack(t *testing.T) {
	dir := repo(t)
	addResult(t, dir, "a", score())
	write(t, dir, "README.md", "docs only\n")
	commit(t, dir, "docs")
	if err := release(cfg(dir, "v0.1.0")); err != nil {
		t.Fatal(err)
	}
	if tags(t, dir) != "v0.1.0" {
		t.Fatalf("tags %q", tags(t, dir))
	}
	if err := release(cfg(dir, "v0.1.0")); err == nil || !strings.Contains(err.Error(), "exists") {
		t.Errorf("same tag again: got %v", err)
	}
}

func TestReleaseComparesWithTheLastTag(t *testing.T) {
	dir := repo(t)
	addResult(t, dir, "a", score())
	run(t, dir, "tag", "v0.1.0")

	write(t, dir, "plugins/factory-worker/skills/a/SKILL.md", "two\n")
	commit(t, dir, "worse skill")
	bad := score()
	bad.FirstPasses = 2
	addResult(t, dir, "b", bad)
	err := release(cfg(dir, "v0.2.0"))
	if err == nil || !strings.Contains(err.Error(), "regression") || strings.Contains(tags(t, dir), "v0.2.0") {
		t.Fatalf("regression: got %v, tags %q", err, tags(t, dir))
	}

	write(t, dir, "plugins/factory-worker/skills/a/SKILL.md", "three\n")
	commit(t, dir, "better skill")
	addResult(t, dir, "c", score())
	if err := release(cfg(dir, "v0.2.0")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tags(t, dir), "v0.2.0") {
		t.Fatalf("tags %q", tags(t, dir))
	}
}

func TestReleaseWantsABaselineUnlessToldNot(t *testing.T) {
	dir := repo(t)
	run(t, dir, "tag", "v0.0.1")
	write(t, dir, "plugins/factory-worker/skills/a/SKILL.md", "two\n")
	commit(t, dir, "skill")
	addResult(t, dir, "a", score())
	err := release(cfg(dir, "v0.1.0"))
	if err == nil || !strings.Contains(err.Error(), "-no-baseline") {
		t.Fatalf("got %v", err)
	}
	c := cfg(dir, "v0.1.0")
	c.NoBaseline = true
	if err := release(c); err != nil {
		t.Fatal(err)
	}
}

func TestReleasePushesTheTag(t *testing.T) {
	dir := repo(t)
	remote := t.TempDir()
	run(t, remote, "init", "-q", "--bare")
	run(t, dir, "remote", "add", "origin", remote)
	addResult(t, dir, "a", score())
	c := cfg(dir, "v0.1.0")
	c.Push, c.Remote = true, "origin"
	if err := release(c); err != nil {
		t.Fatal(err)
	}
	if got := run(t, dir, "--git-dir="+remote, "tag", "-l"); got != "v0.1.0" {
		t.Fatalf("remote tags %q", got)
	}
}
