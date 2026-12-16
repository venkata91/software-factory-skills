// Command release tags a new version of the skills pack, but only when the
// eval result for HEAD is no worse than the last tag's.
//
//	go run ./tools/release -tag v0.2.0
//
// It wants a clean worktree, a new vX.Y.Z tag, skillcheck passing, and a
// committed result in evals/results for the pack at HEAD, made by
// tools/eval locally or downloaded from the eval workflow. It compares
// that against the result for the latest v* tag's pack and tags HEAD only
// when no metric got worse by more than one task's worth.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/venkata91/software-factory-skills/tools/internal/result"
)

type config struct {
	Dir        string // the skills repo
	Tag        string
	Results    string // relative to Dir
	NoBaseline bool
	Push       bool
	Remote     string
	Skillcheck bool
	Out        io.Writer
}

var tagRe = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

func main() {
	c := config{Out: os.Stdout, Skillcheck: true}
	flag.StringVar(&c.Dir, "C", ".", "the skills repo")
	flag.StringVar(&c.Tag, "tag", "", "the version to tag, vX.Y.Z")
	flag.StringVar(&c.Results, "results", "evals/results", "where the eval results are")
	flag.BoolVar(&c.NoBaseline, "no-baseline", false, "tag even though the last tag has no eval result")
	flag.BoolVar(&c.Push, "push", true, "push the tag")
	flag.StringVar(&c.Remote, "remote", "origin", "where to push the tag")
	flag.Parse()
	if err := release(c); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

func release(c config) error {
	if !tagRe.MatchString(c.Tag) {
		return fmt.Errorf("-tag %q: want vX.Y.Z", c.Tag)
	}
	if _, err := git(c.Dir, "rev-parse", "-q", "--verify", "refs/tags/"+c.Tag); err == nil {
		return fmt.Errorf("tag %s already exists", c.Tag)
	}
	if st, err := git(c.Dir, "status", "--porcelain"); err != nil {
		return err
	} else if st != "" {
		return errors.New("the worktree has changes, commit them (and the eval result) first")
	}
	if c.Skillcheck {
		cmd := exec.Command("go", "run", "./tools/skillcheck")
		cmd.Dir, cmd.Stdout, cmd.Stderr = c.Dir, c.Out, c.Out
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("skillcheck: %w", err)
		}
	}
	pack, err := git(c.Dir, "rev-parse", "HEAD:plugins/factory-worker")
	if err != nil {
		return err
	}
	headTasks, err := taskIDs(c.Dir, "HEAD")
	if err != nil {
		return err
	}
	results, err := resultsAt(c.Dir, "HEAD", c.Results)
	if err != nil {
		return err
	}
	head := result.ForPack(results, pack, headTasks)
	if head == nil {
		return fmt.Errorf("no complete eval result in %s for HEAD's pack %s and its %d tasks: run go run ./tools/eval with no -only, or download the eval workflow's result, and commit it", c.Results, pack[:12], len(headTasks))
	}

	var base *result.Result
	prev, err := latestTag(c.Dir)
	if err != nil {
		return err
	}
	compare := true
	if prev != "" {
		basePack, err := git(c.Dir, "rev-parse", prev+":plugins/factory-worker")
		if err != nil {
			return err
		}
		// The baseline is what the tag shipped with, from its own tree, so a
		// later commit can't swap it out.
		tagResults, err := resultsAt(c.Dir, prev, c.Results)
		if err != nil {
			return err
		}
		baseTasks, err := taskIDs(c.Dir, prev)
		if err != nil {
			return err
		}
		base = result.ForPack(tagResults, basePack, baseTasks)
		switch {
		case c.NoBaseline:
			fmt.Fprintf(c.Out, "-no-baseline: tagging without comparing with %s\n", prev)
			base, compare = nil, false
		case len(tagResults) == 0:
			return fmt.Errorf("%s predates the evals (no %s in its tree): pass -no-baseline to tag the first release that has them", prev, c.Results)
		case basePack == pack:
			fmt.Fprintf(c.Out, "same pack as %s, the worker skills didn't change, so there is nothing to compare\n", prev)
			base, compare = nil, false
		case !result.SameTasks(baseTasks, headTasks):
			return fmt.Errorf("the eval tasks changed since %s, so its result doesn't compare with HEAD's: pass -no-baseline to tag anyway", prev)
		case base == nil:
			return fmt.Errorf("%s has no complete eval result for its pack %s in its tree, so there is nothing to compare with: pass -no-baseline to tag anyway", prev, basePack[:12])
		default:
			fmt.Fprintf(c.Out, "comparing %s (%s) with HEAD (%s)\n", prev, base.Version, head.Version)
		}
	}
	var report, regressions []string
	if compare {
		report, regressions, err = Compare(base, head)
	}
	for _, l := range report {
		fmt.Fprintln(c.Out, " ", l)
	}
	if err != nil {
		return err
	}
	if len(regressions) > 0 {
		for _, r := range regressions {
			fmt.Fprintln(c.Out, "regression:", r)
		}
		return fmt.Errorf("%d regressions, not tagging %s", len(regressions), c.Tag)
	}

	msg := c.Tag + "\n\neval " + head.Version + "\n" + strings.Join(report, "\n") + "\n"
	if _, err := git(c.Dir, "tag", "-a", c.Tag, "-m", msg); err != nil {
		return err
	}
	fmt.Fprintln(c.Out, "tagged", c.Tag)
	if c.Push {
		if _, err := git(c.Dir, "push", c.Remote, "refs/tags/"+c.Tag); err != nil {
			return fmt.Errorf("tagged %s but the push failed: %w", c.Tag, err)
		}
		fmt.Fprintln(c.Out, "pushed", c.Tag, "to", c.Remote)
	}
	return nil
}

// resultsAt reads the results committed under dir in ref's tree.
func resultsAt(repo, ref, dir string) ([]*result.Result, error) {
	out, err := git(repo, "ls-tree", "--name-only", ref, strings.TrimSuffix(dir, "/")+"/")
	if err != nil {
		return nil, err
	}
	var rs []*result.Result
	for _, p := range strings.Fields(out) {
		if !strings.HasSuffix(p, ".json") {
			continue
		}
		b, err := git(repo, "show", ref+":"+p)
		if err != nil {
			return nil, err
		}
		r, err := result.Parse(ref+":"+p, []byte(b))
		if err != nil {
			return nil, err
		}
		rs = append(rs, r)
	}
	return rs, nil
}

// taskIDs lists the eval tasks in ref's tree.
func taskIDs(dir, ref string) ([]string, error) {
	out, err := git(dir, "ls-tree", "--name-only", ref, "evals/tasks/")
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, p := range strings.Fields(out) {
		if id := filepath.Base(p); id != ".gitkeep" {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// latestTag is the highest vX.Y.Z tag, or "" when there is none.
func latestTag(dir string) (string, error) {
	out, err := git(dir, "tag", "-l", "v*", "--sort=-v:refname")
	if err != nil {
		return "", err
	}
	for _, t := range strings.Fields(out) {
		if tagRe.MatchString(t) {
			return t, nil
		}
	}
	return "", nil
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
