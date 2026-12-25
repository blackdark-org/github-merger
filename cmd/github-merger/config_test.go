package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BlackDark/github-merger/internal/decide"
)

func TestLoadConfigDefaults(t *testing.T) {
	opt, err := loadYAML(t, "repos:\n  - acme/app\n")
	if err != nil {
		t.Fatal(err)
	}
	if opt.Interval != time.Minute || opt.Decide.Settle != time.Minute || opt.Decide.NoChecksAfter != 0 {
		t.Fatalf("interval %s settle %s no-checks %s", opt.Interval, opt.Decide.Settle, opt.Decide.NoChecksAfter)
	}
	if opt.Decide.DefaultMergeMethod != decide.MethodMerge || opt.Decide.SquashLabel != "squash" {
		t.Fatalf("method config = %+v", opt.Decide)
	}
	if len(opt.Decide.Require) != 1 || opt.Decide.Require[0] != "automerge" {
		t.Fatalf("require = %v", opt.Decide.Require)
	}
	if len(opt.Repos) != 1 || opt.Repos[0].Owner != "acme" || opt.Repos[0].Name != "app" {
		t.Fatalf("repo = %+v", opt.Repos)
	}
	if opt.Org != "" {
		t.Fatalf("org = %q", opt.Org)
	}
}

func TestLoadConfigEmptyRequireDefaults(t *testing.T) {
	opt, err := loadYAML(t, "repos:\n  - acme/app\nlabels:\n  require: []\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(opt.Decide.Require) != 1 || opt.Decide.Require[0] != "automerge" {
		t.Fatalf("require = %v, want [automerge]", opt.Decide.Require)
	}
}

func TestLoadConfigNoChecksAfter(t *testing.T) {
	opt, err := loadYAML(t, "merge_without_checks_after: 10m\nrepos:\n  - acme/app\n")
	if err != nil {
		t.Fatal(err)
	}
	if opt.Decide.NoChecksAfter != 10*time.Minute {
		t.Fatalf("no-checks = %s", opt.Decide.NoChecksAfter)
	}
}

func TestLoadConfigOrg(t *testing.T) {
	cfg, err := loadYAML(t, "org: acme\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Org != "acme" {
		t.Fatalf("org = %q", cfg.Org)
	}
	if len(cfg.Repos) != 0 {
		t.Fatalf("repos = %+v", cfg.Repos)
	}
}

func TestLoadConfigRejects(t *testing.T) {
	tests := []struct {
		name string
		yaml string
	}{
		{name: "repo without owner", yaml: "repos:\n  - noslash\n"},
		{name: "org with slash", yaml: "org: acme/team\n"},
		{name: "no repos or org", yaml: "interval: 30s\n"},
		{name: "negative no-checks delay", yaml: "merge_without_checks_after: -1m\nrepos:\n  - acme/app\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := loadYAML(t, tt.yaml); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func loadYAML(t *testing.T, body string) (config, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return loadConfig(path)
}

func TestLoadConfigRejectsUnknownKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("repos:\n  - acme/app\nlabels:\n  blocked: [wip]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(path); err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("err = %v, want the unknown key named", err)
	}
}

func TestLoadConfigExample(t *testing.T) {
	if _, err := loadConfig("../../config.example.yaml"); err != nil {
		t.Fatal(err)
	}
}
