package tests

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	regesto "github.com/prof18/regesto"
	"github.com/prof18/regesto/internal/config"
	regestoinstall "github.com/prof18/regesto/internal/install"
)

type installJSON struct {
	SchemaVersion int                 `json:"schema_version"`
	DryRun        bool                `json:"dry_run"`
	Plan          regestoinstall.Plan `json:"plan"`
}

func installConfig(t *testing.T, root string, integrations string) *config.Config {
	t.Helper()
	materializeInstallHook(t, root)
	path := filepath.Join(root, "config.toml")
	body := "machine = \"testbox\"\nintegrations = [" + integrations + "]\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func materializeInstallHook(t *testing.T, root string) {
	t.Helper()
	files, err := regesto.InstanceFiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, relative := range []string{"adapters/antigravity/hooks/pre-invocation.sh", "adapters/claude/hooks/session-start.sh", "adapters/copilot/hooks/session-start.sh", "adapters/cursor/hooks/session-start.sh", "adapters/hermes/hooks/pre-llm.sh"} {
		path := filepath.Join(root, filepath.FromSlash(relative))
		writeAt(t, root, relative, string(files[relative]))
		if err := os.Chmod(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeAt(t, root, "adapters/opencode/plugins/regesto.ts", string(files["adapters/opencode/plugins/regesto.ts"]))
}

func installHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, dir := range []string{".claude", ".codex"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

// treeSnapshot records regular files, directories, and symlink targets. It is
// intentionally small and local: the dry-run contract is that HOME is byte and
// directory-shape identical after the command.
func treeSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			out[rel] = "link:" + target
			return nil
		}
		if info.IsDir() {
			out[rel] = "dir"
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out[rel] = "file:" + string(body)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func agentSnapshot(t *testing.T, home string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, dir := range []string{".claude", ".codex"} {
		for path, value := range treeSnapshot(t, filepath.Join(home, dir)) {
			out[filepath.Join(dir, path)] = value
		}
	}
	return out
}

func runInstallJSON(t *testing.T, cfgPath string, args ...string) installJSON {
	t.Helper()
	cmdArgs := append([]string{"run", "./cmd/regesto", "--config", cfgPath, "install", "--json"}, args...)
	cmd := exec.Command("go", cmdArgs...)
	cmd.Dir = repoRoot(t)
	cmd.Env = append(os.Environ(), "HOME="+os.Getenv("HOME"), "GOTELEMETRY=off", "GOCACHE="+t.TempDir(), "GOPATH="+t.TempDir())
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("install command: %v\nstderr: %s\nstdout: %s", err, stderr.String(), stdout.String())
	}
	var got installJSON
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("invalid install JSON: %v\n%s", err, stdout.String())
	}
	return got
}

func TestInstallDryRunIsInertAndJSONIsComplete(t *testing.T) {
	home := installHome(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".claude", "CLAUDE.md"), []byte("foreign\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := installConfig(t, root, `"claude", "codex"`)
	before := agentSnapshot(t, home)
	beforeRoot := treeSnapshot(t, root)
	got := runInstallJSON(t, cfg.Path, "--dry-run")
	if got.SchemaVersion != 1 || !got.DryRun || got.Plan.KBRoot != root {
		t.Fatalf("unexpected dry-run envelope: %+v", got)
	}
	if got.Plan.Changes() == 0 {
		t.Fatal("dry-run unexpectedly planned no changes")
	}
	after := agentSnapshot(t, home)
	if len(after) != len(before) {
		t.Fatalf("dry-run changed HOME: before=%v after=%v", before, after)
	}
	for path, want := range before {
		if got := after[path]; got != want {
			t.Fatalf("dry-run changed %s: %q -> %q", path, want, got)
		}
	}
	afterRoot := treeSnapshot(t, root)
	if len(afterRoot) != len(beforeRoot) {
		t.Fatalf("dry-run changed instance: before=%v after=%v", beforeRoot, afterRoot)
	}
	for path, want := range beforeRoot {
		if got := afterRoot[path]; got != want {
			t.Fatalf("dry-run changed instance %s: %q -> %q", path, want, got)
		}
	}
	for _, item := range got.Plan.Items {
		if item.CanonicalTarget == "" || item.DryRun == "" || item.IntendedState == "" {
			t.Fatalf("plan item lacks disclosure: %+v", item)
		}
	}
}

func TestInstallApplyAndSecondPlanAreNoOp(t *testing.T) {
	home := installHome(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".claude", "CLAUDE.md"), []byte("foreign\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := installConfig(t, root, `"claude"`)
	plan, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Changes() == 0 {
		t.Fatal("initial plan unexpectedly has no changes")
	}
	if _, err := regestoinstall.Apply(plan); err != nil {
		t.Fatal(err)
	}
	second, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if second.Changes() != 0 {
		var changes []string
		for _, item := range second.Items {
			if item.Action == "create" || item.Action == "update" || item.Action == "replace" || item.Action == "remove" {
				changes = append(changes, item.ID+":"+item.Action)
			}
		}
		t.Fatalf("second plan still mutates: %s", strings.Join(changes, ", "))
	}
}

func TestCopilotHookRegistrationMergesLosslesslyInFlatLayout(t *testing.T) {
	home := installHome(t)
	if err := os.MkdirAll(filepath.Join(home, ".copilot", "hooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	cfg := installConfig(t, root, `"copilot"`)
	hookCommand := filepath.Join(root, "adapters", "copilot", "hooks", "session-start.sh")
	existing := `{
  "hooks": {
    "SessionStart": [
      { "type": "command", "command": "keep-me-foreign" }
    ]
  },
  "defaultMode": "plan"
}
`
	settings := filepath.Join(home, ".copilot", "hooks", "regesto.json")
	if err := os.WriteFile(settings, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	plan, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	var hookItem *regestoinstall.Item
	for i := range plan.Items {
		if plan.Items[i].Kind == "hook" {
			hookItem = &plan.Items[i]
			break
		}
	}
	if hookItem == nil || hookItem.Action != "update" {
		t.Fatalf("copilot hook plan = %+v", hookItem)
	}
	if _, err := regestoinstall.Apply(plan); err != nil {
		t.Fatal(err)
	}
	body := string(mustRead(t, settings))
	for _, want := range []string{"keep-me-foreign", `"defaultMode": "plan"`, hookCommand} {
		if !strings.Contains(body, want) {
			t.Fatalf("merged copilot hooks lost %q:\n%s", want, body)
		}
	}
	var parsed struct {
		Hooks struct {
			SessionStart []struct {
				Type    string `json:"type"`
				Command string `json:"command"`
			} `json:"SessionStart"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatal(err)
	}
	regestoEntries := 0
	for _, entry := range parsed.Hooks.SessionStart {
		if entry.Command == hookCommand {
			regestoEntries++
			if entry.Type != "command" {
				t.Fatalf("copilot entry is not a flat command: %+v", entry)
			}
		}
	}
	if regestoEntries != 1 {
		t.Fatalf("regesto registered %d times, want once", regestoEntries)
	}
	second, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if second.Changes() != 0 {
		t.Fatalf("second copilot plan has %d changes", second.Changes())
	}
	// A Claude-style nested entry with the same command must not be duplicated.
	nested := `{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"` + hookCommand + `"}]}]},"foreign":true}`
	if err := os.WriteFile(settings, []byte(nested), 0o644); err != nil {
		t.Fatal(err)
	}
	third, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if third.Changes() != 0 {
		t.Fatalf("nested equivalent command re-registered: %d changes", third.Changes())
	}
}

func TestCursorHookRegistrationMergesLosslessly(t *testing.T) {
	home := installHome(t)
	if err := os.MkdirAll(filepath.Join(home, ".cursor"), 0o755); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	cfg := installConfig(t, root, `"cursor"`)
	hookCommand := filepath.Join(root, "adapters", "cursor", "hooks", "session-start.sh")
	existing := `{
  "version": 1,
  "hooks": {
    "sessionStart": [
      { "command": "./hooks/keep-me-foreign.sh", "timeout": 5 }
    ],
    "preToolUse": [
      { "command": "./hooks/audit.sh" }
    ]
  }
}
`
	settings := filepath.Join(home, ".cursor", "hooks.json")
	if err := os.WriteFile(settings, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	plan, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	var hookItem *regestoinstall.Item
	for i := range plan.Items {
		if plan.Items[i].Kind == "hook" {
			hookItem = &plan.Items[i]
			break
		}
	}
	if hookItem == nil || hookItem.Action != "update" {
		t.Fatalf("cursor hook plan = %+v", hookItem)
	}
	if _, err := regestoinstall.Apply(plan); err != nil {
		t.Fatal(err)
	}
	body := string(mustRead(t, settings))
	for _, want := range []string{`"./hooks/keep-me-foreign.sh"`, `"./hooks/audit.sh"`, `"preToolUse"`, hookCommand, `"timeout": 15`} {
		if !strings.Contains(body, want) {
			t.Fatalf("merged cursor hooks lost %q:\n%s", want, body)
		}
	}
	var parsed struct {
		Version json.Number `json:"version"`
		Hooks   struct {
			SessionStart []struct {
				Command string      `json:"command"`
				Timeout json.Number `json:"timeout"`
			} `json:"sessionStart"`
			PreToolUse []struct {
				Command string `json:"command"`
			} `json:"preToolUse"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Version.String() != "1" {
		t.Fatalf("cursor hooks version = %q", parsed.Version)
	}
	if len(parsed.Hooks.PreToolUse) != 1 || parsed.Hooks.PreToolUse[0].Command != "./hooks/audit.sh" {
		t.Fatalf("cursor lost foreign preToolUse:\n%s", body)
	}
	regestoEntries := 0
	for _, entry := range parsed.Hooks.SessionStart {
		if entry.Command == hookCommand {
			regestoEntries++
			if entry.Timeout.String() != "15" {
				t.Fatalf("cursor handler timeout = %q, want 15", entry.Timeout)
			}
		}
	}
	if regestoEntries != 1 {
		t.Fatalf("cursor registered %d times, want once", regestoEntries)
	}
	second, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if second.Changes() != 0 {
		t.Fatalf("second cursor plan has %d changes", second.Changes())
	}
}

func TestAntigravityHookRegistrationMergesLosslesslyInNamedLayout(t *testing.T) {
	home := installHome(t)
	if err := os.MkdirAll(filepath.Join(home, ".gemini", "config"), 0o755); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	cfg := installConfig(t, root, `"antigravity"`)
	hookCommand := filepath.Join(root, "adapters", "antigravity", "hooks", "pre-invocation.sh")
	existing := `{
  "foreign-linter": {
    "PostToolUse": [
      {
        "matcher": "run_command",
        "hooks": [ { "command": "keep-me-foreign" } ]
      }
    ]
  },
  "regesto": {
    "enabled": true,
    "Stop": [ { "command": "keep-me-too" } ]
  }
}
`
	settings := filepath.Join(home, ".gemini", "config", "hooks.json")
	if err := os.WriteFile(settings, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	plan, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	var hookItem *regestoinstall.Item
	for i := range plan.Items {
		if plan.Items[i].Kind == "hook" {
			hookItem = &plan.Items[i]
			break
		}
	}
	if hookItem == nil || hookItem.Action != "update" {
		t.Fatalf("antigravity hook plan = %+v", hookItem)
	}
	if _, err := regestoinstall.Apply(plan); err != nil {
		t.Fatal(err)
	}
	body := string(mustRead(t, settings))
	for _, want := range []string{"foreign-linter", "keep-me-foreign", "keep-me-too", `"enabled": true`, hookCommand} {
		if !strings.Contains(body, want) {
			t.Fatalf("merged antigravity hooks lost %q:\n%s", want, body)
		}
	}
	var parsed struct {
		Regesto struct {
			Enabled       *bool `json:"enabled"`
			PreInvocation []struct {
				Type    string `json:"type"`
				Command string `json:"command"`
			} `json:"PreInvocation"`
			Stop []struct {
				Command string `json:"command"`
			} `json:"Stop"`
		} `json:"regesto"`
	}
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Regesto.Enabled == nil || !*parsed.Regesto.Enabled {
		t.Fatalf("regesto definition lost its enabled key:\n%s", body)
	}
	if len(parsed.Regesto.Stop) != 1 || parsed.Regesto.Stop[0].Command != "keep-me-too" {
		t.Fatalf("regesto definition lost its foreign Stop handler:\n%s", body)
	}
	regestoEntries := 0
	for _, entry := range parsed.Regesto.PreInvocation {
		if entry.Command == hookCommand {
			regestoEntries++
			if entry.Type != "command" {
				t.Fatalf("antigravity handler is not a command entry: %+v", entry)
			}
		}
	}
	if regestoEntries != 1 {
		t.Fatalf("regesto registered %d times, want once", regestoEntries)
	}
	second, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if second.Changes() != 0 {
		t.Fatalf("second antigravity plan has %d changes", second.Changes())
	}
}

func TestInstallSharedInstructionTargetUsesOneOwnerAndBackup(t *testing.T) {
	home := installHome(t)
	root := t.TempDir()
	materializeInstallHook(t, root)
	instructions := filepath.Join(home, ".dotfiles", "AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(instructions), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(instructions, []byte("keep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "config.toml"), []byte("machine = \"testbox\"\nintegrations = [\"claude\", \"codex\"]\n[integrations.claude]\ninstructions_file = \"~/.dotfiles/AGENTS.md\"\n[integrations.codex]\ninstructions_file = \"~/.dotfiles/AGENTS.md\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(filepath.Join(root, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	plan, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	var instruction *regestoinstall.Item
	for i := range plan.Items {
		if plan.Items[i].Kind == "instructions" {
			instruction = &plan.Items[i]
			break
		}
	}
	if instruction == nil || instruction.Action != "update" {
		t.Fatalf("shared instruction plan = %+v", instruction)
	}
	if strings.Join(instruction.Owners, ",") != "claude,codex" {
		t.Fatalf("owners = %v, want stable shared owners", instruction.Owners)
	}
	result, err := regestoinstall.Apply(plan)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Backups) != 1 {
		t.Fatalf("backups = %v, want one shared-target backup", result.Backups)
	}
	backupBody, err := os.ReadFile(result.Backups[0])
	if err != nil {
		t.Fatal(err)
	}
	canonicalInstructions, err := regestoinstall.CanonicalTarget(instructions)
	if err != nil {
		t.Fatal(err)
	}
	if string(backupBody) != "keep me\n" || filepath.Dir(result.Backups[0]) != filepath.Dir(canonicalInstructions) {
		t.Fatalf("backup %q not beside target or did not preserve original", result.Backups[0])
	}
	if strings.Count(string(mustRead(t, instructions)), "regesto:section:start") != 1 {
		t.Fatal("shared instructions did not receive exactly one section")
	}
}

func TestInstallPreservesForeignSkillCollision(t *testing.T) {
	home := installHome(t)
	root := t.TempDir()
	collision := filepath.Join(home, ".claude", "skills", "regesto-search")
	if err := os.MkdirAll(filepath.Dir(collision), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(collision, []byte("foreign skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := installConfig(t, root, `"claude"`)
	plan, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range plan.Items {
		if item.Kind == "skill-link" && strings.HasSuffix(item.CanonicalTarget, "regesto-search") && item.Action != "skip" {
			t.Fatalf("foreign collision plan = %+v", item)
		}
	}
	if _, err := regestoinstall.Apply(plan); err != nil {
		t.Fatal(err)
	}
	if got := string(mustRead(t, collision)); got != "foreign skill\n" {
		t.Fatalf("foreign skill collision changed to %q", got)
	}
}

func TestInstallPreservesDanglingLinksWithoutOwnershipProof(t *testing.T) {
	home := installHome(t)
	root := t.TempDir()
	skills := filepath.Join(home, ".claude", "skills")
	if err := os.MkdirAll(skills, 0o755); err != nil {
		t.Fatal(err)
	}
	owned := filepath.Join(skills, "retired-regesto-skill")
	foreign := filepath.Join(skills, "foreign-skill")
	if err := os.Symlink(filepath.Join(root, ".state", "skills", "retired-regesto-skill"), owned); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "missing"), foreign); err != nil {
		t.Fatal(err)
	}
	cfg := installConfig(t, root, `"claude"`)
	plan, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := regestoinstall.Apply(plan); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(owned); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("unproven stage link was not preserved: info=%v err=%v", info, err)
	}
	if info, err := os.Lstat(foreign); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("foreign dangling link was not preserved: info=%v err=%v", info, err)
	}
}

func TestInstallCustomIntegrationUsesOnlyConfiguredPaths(t *testing.T) {
	home := installHome(t)
	root := t.TempDir()
	skills := filepath.Join(home, ".synthetic", "skills")
	instructions := filepath.Join(home, ".synthetic", "AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(instructions), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(instructions, []byte("synthetic foreign content\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	body := "integrations = [\"synthetic\"]\n[integrations.synthetic]\nprofile = \"generic\"\nskills_dir = \"" + skills + "\"\ninstructions_file = \"" + instructions + "\"\n"
	path := filepath.Join(root, "config.toml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := regestoinstall.Build(cfg, regestoinstall.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := regestoinstall.Apply(plan); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"regesto-search", "regesto-write", "regesto-promote"} {
		if info, err := os.Lstat(filepath.Join(skills, name)); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("configured skill %s missing: info=%v err=%v", name, info, err)
		}
	}
	if !strings.Contains(string(mustRead(t, instructions)), "regesto:section:start") {
		t.Fatal("configured instruction target did not receive section")
	}
}

func TestInstallShimForwardsDryRunAndCustomConfigToCheckoutSource(t *testing.T) {
	files, err := regesto.InstanceFiles()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeAt(t, root, "bin/regesto-install", string(files["bin/regesto-install"]))
	shim := filepath.Join(root, "bin", "regesto-install")
	if err := os.Chmod(shim, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAt(t, root, "go.mod", "module fixture\n")
	tools := t.TempDir()
	writeAt(t, tools, "go", "#!/bin/sh\nprintf 'source:%s\\n' \"$*\"\n")
	if err := os.Chmod(filepath.Join(tools, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	pathBin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(pathBin, 0o755); err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(root, "custom.toml")
	cmd := exec.Command(shim, "--dry-run", "--config", custom, "--json")
	cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+tools+string(os.PathListSeparator)+pathBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("install shim: %v\n%s", err, out)
	}
	want := "source:-C " + root + " run ./cmd/regesto --config " + custom + " install --dry-run --json --engine-link " + filepath.Join(pathBin, "regesto") + " --engine-target " + filepath.Join(root, "bin", "regesto")
	if !strings.Contains(string(out), want) {
		t.Fatalf("shim output = %q, want %q", out, want)
	}
}

func TestInstallShimFallsBackToExistingCheckoutEngineWithoutGo(t *testing.T) {
	files, err := regesto.InstanceFiles()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeAt(t, root, "bin/regesto-install", string(files["bin/regesto-install"]))
	shim := filepath.Join(root, "bin", "regesto-install")
	if err := os.Chmod(shim, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAt(t, root, "go.mod", "module fixture\n")
	writeAt(t, root, "bin/regesto", "#!/bin/sh\nprintf 'engine:%s\\n' \"$*\"\n")
	if err := os.Chmod(filepath.Join(root, "bin", "regesto"), 0o755); err != nil {
		t.Fatal(err)
	}
	tools := t.TempDir()
	for _, name := range []string{"bash", "basename", "dirname"} {
		target, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(tools, name)); err != nil {
			t.Fatal(err)
		}
	}
	home := t.TempDir()
	cmd := exec.Command(shim, "--dry-run")
	cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+tools)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("install shim fallback: %v\n%s", err, out)
	}
	want := "engine:--config " + filepath.Join(root, "config.toml") + " install --dry-run"
	if !strings.Contains(string(out), want) {
		t.Fatalf("fallback output = %q, want %q", out, want)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// Keep the helper's output deterministic if a future test reports snapshots.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
