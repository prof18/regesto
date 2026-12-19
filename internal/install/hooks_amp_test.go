package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ampHookItem(t *testing.T, plan *Plan) *Item {
	t.Helper()
	for i := range plan.Items {
		if plan.Items[i].Kind == "hook-link" && strings.HasSuffix(plan.Items[i].CanonicalTarget, filepath.FromSlash(".config/amp/plugins/regesto.ts")) {
			return &plan.Items[i]
		}
	}
	t.Fatalf("no amp hook-link item in plan:\n%v", plan.Items)
	return nil
}

func TestAmpPluginLinkInstallsAndIsIdempotent(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	cfg := loadTestConfig(t, root, "integrations = [\"amp\"]\n")
	plan, err := Build(cfg, Options{})
	if err != nil {
		t.Fatal(err)
	}
	item := ampHookItem(t, plan)
	want := filepath.Join(root, "adapters", "amp", "plugins", "regesto.ts")
	if item.Action != "create" || item.linkTarget != want || item.CanonicalTarget != mustCanonicalLink(t, filepath.Join(home, ".config/amp/plugins/regesto.ts")) {
		t.Fatalf("unexpected plan item: %+v", item)
	}
	if _, err := Apply(plan); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(home, ".config", "amp", "plugins", "regesto.ts")
	raw, err := os.Readlink(target)
	if err != nil {
		t.Fatalf("plugin link missing after apply: %v", err)
	}
	if filepath.Clean(raw) != want {
		t.Fatalf("plugin link points at %s, want %s", raw, want)
	}
	body, err := os.ReadFile(target)
	if err != nil || !strings.Contains(string(body), "claude-session-start-v1") || !strings.Contains(string(body), "agent.start") {
		t.Fatalf("linked plugin is not the Amp launcher: %v\n%s", err, body)
	}
	second, err := Build(cfg, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := ampHookItem(t, second); got.Action != "current" {
		t.Fatalf("second plan action = %q, want current", got.Action)
	}
	if second.Changes() != 0 {
		t.Fatalf("second amp plan has %d changes", second.Changes())
	}
}

func TestAmpPluginLinkRepairsStaleInstanceLink(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	cfg := loadTestConfig(t, root, "integrations = [\"amp\"]\n")
	target := filepath.Join(home, ".config", "amp", "plugins", "regesto.ts")
	gone := filepath.Join(t.TempDir(), "gone-kb")
	stale := filepath.Join(gone, "adapters", "amp", "plugins", "regesto.ts")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(stale, target); err != nil {
		t.Fatal(err)
	}
	plan, err := Build(cfg, Options{})
	if err != nil {
		t.Fatal(err)
	}
	item := ampHookItem(t, plan)
	if item.Action != "replace" || !strings.Contains(item.CurrentState, "no longer there") {
		t.Fatalf("stale link plan = %q / %q, want replace", item.Action, item.CurrentState)
	}
}
