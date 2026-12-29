package stratum

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.uber.org/zap"
)

// fakeCLI writes a stand-in for stratum-cloud: it records its arguments and
// stdin, and prints the given reply.
func fakeCLI(t *testing.T, reply string, exit int) (dir string) {
	t.Helper()
	dir = t.TempDir()
	script := "#!/bin/sh\necho \"$@\" > " + filepath.Join(dir, "args") + "\ncat > " + filepath.Join(dir, "stdin") +
		"\ncat <<'JSON'\n" + reply + "\nJSON\nexit " + string(rune('0'+exit)) + "\n"
	CLI = filepath.Join(dir, "stratum-cloud")
	if err := os.WriteFile(CLI, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRunPassesParamsOnStdin(t *testing.T) {
	dir := fakeCLI(t, `{"ok": true, "op": "stratum.rule.create", "v": 1, "result": {"rule": {"id": "ab12cd34"}}}`, 0)
	m := New(zap.NewNop())
	out, err := m.Run(context.Background(), "stratum.rule.create", json.RawMessage(`{"interface":"lan","password":"s3cret"}`))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(string(out), `"ab12cd34"`) {
		t.Errorf("result not passed on: %s", out)
	}
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	if strings.TrimSpace(string(args)) != "op stratum.rule.create" {
		t.Errorf("args = %q", args)
	}
	if strings.Contains(string(args), "s3cret") {
		t.Error("a parameter reached the command line")
	}
	in, _ := os.ReadFile(filepath.Join(dir, "stdin"))
	if !strings.Contains(string(in), `"interface":"lan"`) {
		t.Errorf("stdin = %q", in)
	}
}

func TestEmptyParamsBecomeObject(t *testing.T) {
	dir := fakeCLI(t, `{"ok": true, "op": "stratum.state", "result": {}}`, 0)
	if _, err := New(zap.NewNop()).Run(context.Background(), "stratum.state", nil); err != nil {
		t.Fatal(err)
	}
	in, _ := os.ReadFile(filepath.Join(dir, "stdin"))
	if strings.TrimSpace(string(in)) != "{}" {
		t.Errorf("stdin = %q, want {}", in)
	}
}

func TestRefusedIsRejected(t *testing.T) {
	fakeCLI(t, `{"ok": false, "op": "stratum.rule.delete", "code": "not_found", "error": "no rule with id 'x'"}`, 1)
	_, err := New(zap.NewNop()).Run(context.Background(), "stratum.rule.delete", json.RawMessage(`{"id":"x"}`))
	var oe *OpError
	if !errors.As(err, &oe) || !oe.Rejected() || oe.Message != "no rule with id 'x'" {
		t.Fatalf("err = %v", err)
	}
}

func TestApplyFailureIsFailed(t *testing.T) {
	fakeCLI(t, `{"ok": false, "op": "stratum.apply", "code": "failed", "error": "stored, but applying failed: pf"}`, 1)
	_, err := New(zap.NewNop()).Run(context.Background(), "stratum.apply", nil)
	var oe *OpError
	if !errors.As(err, &oe) || oe.Rejected() {
		t.Fatalf("err = %v", err)
	}
}

func TestGarbageReply(t *testing.T) {
	fakeCLI(t, `Traceback (most recent call last):`, 1)
	if _, err := New(zap.NewNop()).Run(context.Background(), "stratum.state", nil); err == nil {
		t.Fatal("want an error for an unreadable reply")
	}
}

func TestNotStratum(t *testing.T) {
	CLI = filepath.Join(t.TempDir(), "missing")
	if Present() {
		t.Fatal("Present with no CLI")
	}
	if _, err := New(zap.NewNop()).Run(context.Background(), "stratum.state", nil); !errors.Is(err, ErrNotStratum) {
		t.Fatalf("err = %v", err)
	}
}

func TestCatalogCoversSensitive(t *testing.T) {
	for op := range SensitiveParams {
		if _, ok := Catalog[op]; !ok {
			t.Errorf("%s missing from the catalog", op)
		}
	}
	for op := range SensitiveResults {
		if _, ok := Catalog[op]; !ok {
			t.Errorf("%s missing from the catalog", op)
		}
	}
	for op := range Catalog {
		if !Handles(op) {
			t.Errorf("%s is not a stratum operation", op)
		}
	}
}

func TestSchemasFollowTheInstalledFirewall(t *testing.T) {
	defer func() { offered = nil }()
	if len(Schemas()) != len(Catalog) {
		t.Error("before the list is read the built-in catalog is offered")
	}
	SetOffered([]string{"stratum.rule.list", "stratum.alias.create", "exec"})
	got := Schemas()
	if len(got) != 2 || got["stratum.rule.list"].Description != Catalog["stratum.rule.list"].Description {
		t.Errorf("schemas = %v", got)
	}
	if got["stratum.alias.create"].Operation != "stratum.alias.create" {
		t.Error("an operation newer than the agent is missing")
	}
}
