package result

import (
	"path/filepath"
	"strings"
	"testing"
)

func complete(pack string, tasks ...string) *Result {
	s := &Score{Tasks: len(tasks), Lanes: len(tasks)}
	s.Fill()
	return &Result{Version: "v", Pack: pack, Date: "2026-01-01T00:00:00Z", Tasks: tasks, Harness: map[string]*Score{"copilot": s}}
}

func TestWriteNeverPutsAPartialRunOverACompleteOne(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.json")
	if err := Write(path, complete("p", "a", "b")); err != nil {
		t.Fatal(err)
	}
	part := complete("p", "a")
	part.Partial = true
	if err := Write(path, part); err == nil || !strings.Contains(err.Error(), "partial") {
		t.Fatalf("want a refusal, got %v", err)
	}
	got, err := Load(path)
	if err != nil || got.Partial || len(got.Tasks) != 2 {
		t.Fatalf("the complete result changed: %+v %v", got, err)
	}
}

func TestWriteMergesHarnessesOnlyForTheSameTasks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.json")
	if err := Write(path, complete("p", "a", "b")); err != nil {
		t.Fatal(err)
	}
	other := complete("p", "a", "b", "c")
	other.Harness = map[string]*Score{"claude": other.Harness["copilot"]}
	if err := Write(path, other); err != nil {
		t.Fatal(err)
	}
	got, _ := Load(path)
	if got.Harness["copilot"] != nil || got.Harness["claude"] == nil {
		t.Fatalf("a run of other tasks kept the old harness: %+v", got.Harness)
	}
}

func TestForPackTakesOnlyCompleteRunsOfTheTasks(t *testing.T) {
	part := complete("p", "a")
	part.Partial = true
	other := complete("p", "a", "c")
	if r := ForPack([]*Result{part, other}, "p", []string{"a", "b"}); r != nil {
		t.Fatalf("got %+v", r)
	}
	full := complete("p", "b", "a")
	if r := ForPack([]*Result{part, other, full}, "p", []string{"a", "b"}); r == nil {
		t.Fatal("the complete run wasn't found")
	}
}
