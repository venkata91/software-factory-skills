package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const goodRegistry = `{"skills":[
 {"name":"implement","plugin":"factory-worker","job":"write code","load":"auto",
  "source":{"repo":"o/r","path":"skills/implement","commit":"0123456789abcdef0123456789abcdef01234567","license":"MIT"},"modified":true},
 {"name":"grill-me","plugin":"factory-captain","job":"grill the user","load":"typed","source":null,"modified":false}
]}`

const marketplaceJSON = `{"name":"m","plugins":[
 {"name":"factory-worker","source":"./plugins/factory-worker"},
 {"name":"factory-captain","source":"./plugins/factory-captain"}]}`

func goodTree() map[string]string {
	return map[string]string{
		"registry.json":                                    goodRegistry,
		".claude-plugin/marketplace.json":                  marketplaceJSON,
		"plugins/factory-worker/skills/implement/SKILL.md": "---\nname: implement\ndescription: d\n---\n\nWrite code. Merge unrelated concerns? No.\n",
		"plugins/factory-captain/skills/grill-me/SKILL.md": "---\nname: grill-me\ndescription: d\ndisable-model-invocation: true\n---\n\nAsk. Then git push is fine here.\n",
	}
}

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, body := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestGoodTreePasses(t *testing.T) {
	if errs := Check(writeTree(t, goodTree())); len(errs) != 0 {
		t.Fatalf("want no problems, got %v", errs)
	}
}

func TestProblems(t *testing.T) {
	cases := []struct {
		name string
		edit func(map[string]string)
		want string
	}{
		{"duplicate job", func(f map[string]string) {
			f["registry.json"] = strings.Replace(goodRegistry, `"grill the user"`, `"write code"`, 1)
		}, `job "write code" is claimed by implement and grill-me`},
		{"unregistered skill", func(f map[string]string) {
			f["plugins/factory-captain/skills/stow/SKILL.md"] = "---\nname: stow\ndescription: d\n---\n"
		}, "plugins/factory-captain/skills/stow has no registry entry"},
		{"missing skill", func(f map[string]string) {
			delete(f, "plugins/factory-worker/skills/implement/SKILL.md")
		}, "implement: plugins/factory-worker/skills/implement/SKILL.md is missing"},
		{"worker delivery command", func(f map[string]string) {
			f["plugins/factory-worker/skills/implement/scripts/x.sh"] = "#!/bin/sh\ngit push origin HEAD\n"
		}, `plugins/factory-worker/skills/implement/scripts/x.sh:2: worker skills must not deliver ("git push")`},
		{"worker gh write", func(f map[string]string) {
			f["plugins/factory-worker/skills/implement/SKILL.md"] += "Run `gh pr create`.\n"
		}, `worker skills must not deliver ("gh pr")`},
		{"typed without disable flag", func(f map[string]string) {
			f["plugins/factory-captain/skills/grill-me/SKILL.md"] = "---\nname: grill-me\ndescription: d\n---\n"
		}, "grill-me: load is typed but SKILL.md lacks disable-model-invocation: true"},
		{"auto with disable flag", func(f map[string]string) {
			f["plugins/factory-worker/skills/implement/SKILL.md"] = "---\nname: implement\ndescription: d\ndisable-model-invocation: true\n---\n"
		}, "implement: SKILL.md has disable-model-invocation: true but load is auto"},
		{"name mismatch", func(f map[string]string) {
			f["plugins/factory-worker/skills/implement/SKILL.md"] = "---\nname: build\ndescription: d\n---\n"
		}, `implement: SKILL.md name is "build"`},
		{"bad source", func(f map[string]string) {
			f["registry.json"] = strings.Replace(goodRegistry, `"commit":"0123456789abcdef0123456789abcdef01234567"`, `"commit":"main"`, 1)
		}, "implement: source.commit must be a full 40-character sha"},
		{"unknown plugin", func(f map[string]string) {
			f["registry.json"] = strings.Replace(goodRegistry, `"plugin":"factory-captain"`, `"plugin":"factory-other"`, 1)
		}, `grill-me: plugin "factory-other" is not in marketplace.json`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := goodTree()
			c.edit(files)
			errs := Check(writeTree(t, files))
			for _, e := range errs {
				if strings.Contains(e.Error(), c.want) {
					return
				}
			}
			t.Fatalf("want a problem containing %q, got %v", c.want, errs)
		})
	}
}

func TestRepoPasses(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..")
	if errs := Check(root); len(errs) != 0 {
		t.Fatalf("this repo fails skillcheck: %v", errs)
	}
}
