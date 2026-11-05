// @author Seok Kyun. Choi.
// @since 2026-11-05
package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/hive-ao/go-sshman/internal/allow"
)

type envelope struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	Meta   struct{ Total int }
	Error  struct {
		Code         string
		Message      string
		HumanCommand string `json:"human_command"`
	}
}

// run executes sshman in-process with args and returns the exit code and the
// real stdout (what a caller such as sshman-mcp reads).
func run(t *testing.T, args ...string) (int, envelope, string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	code := execute(args)
	os.Stdout = old
	_ = w.Close()
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	var env envelope
	_ = json.Unmarshal(buf.Bytes(), &env)
	return code, env, buf.String()
}

func isolate(t *testing.T, allowed ...string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("SSHMAN_CONFIG", filepath.Join(dir, "sshman.json"))
	t.Setenv("SSHMAN_SSH_CONFIG", filepath.Join(dir, "ssh_config"))
	p := filepath.Join(dir, "allow.yaml")
	if len(allowed) > 0 {
		body := "sshman:\n"
		for _, a := range allowed {
			body += "  - " + a + "\n"
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(allow.SetPathForTest(p))
}

func TestAgentClosedCommandsAreNotAllowedByDefault(t *testing.T) {
	for _, args := range [][]string{
		{"tunnel", "add", "t1", "--", "-N", "-L", "18200:10.0.0.1:18200", "user@host"},
		{"tunnel", "add", "t1", "--command", "sh", "--", "-c", "id"},
		{"tunnel", "edit", "t1", "--command", "sh"},
		{"tunnel", "rm", "t1"},
		{"host", "add", "h1", "--hostname", "example.com"},
		{"host", "edit", "h1", "--hostname", "example.org"},
		{"host", "rm", "h1"},
		{"config", "export-ssh"},
	} {
		isolate(t)
		code, env, out := run(t, append([]string{"--agent"}, args...)...)
		if code != 4 || env.Status != "error" || env.Error.Code != "not_allowed" || env.Error.HumanCommand == "" {
			t.Errorf("%v: exit %d\n%s", args, code, out)
		}
	}
}

func TestAgentAllowedAddThenList(t *testing.T) {
	isolate(t, "tunnel add")
	code, env, out := run(t, "--agent", "tunnel", "add", "t1", "--", "-N", "-L", "18200:10.0.0.1:18200", "user@host")
	if code != 0 || env.Status != "success" {
		t.Fatalf("add: exit %d\n%s", code, out)
	}
	code, env, out = run(t, "--agent", "tunnel", "list")
	var rows []struct{ Name, Status string }
	if code != 0 || json.Unmarshal(env.Data, &rows) != nil || env.Meta.Total != len(rows) {
		t.Fatalf("list: exit %d\n%s", code, out)
	}
	found := false
	for _, r := range rows {
		if r.Name == "t1" {
			found = r.Status == "Stopped"
		}
	}
	if !found {
		t.Fatalf("t1 (Stopped) not in the list:\n%s", out)
	}
}

func TestAgentOtherOpsStayClosedWhenOneIsAllowed(t *testing.T) {
	isolate(t, "tunnel add")
	code, env, _ := run(t, "--agent", "host", "add", "h1", "--hostname", "example.com")
	if code != 4 || env.Error.Code != "not_allowed" {
		t.Errorf("host add: exit %d %+v", code, env.Error)
	}
}

func TestAgentRefusesTerminalCommands(t *testing.T) {
	for _, args := range [][]string{
		{"host", "connect", "h1"},
		{"tunnel", "add", "t1", "--ask-password", "--", "-N", "x"},
		{"host", "add", "h1", "--hostname", "x", "--ask-password"},
		{"tui"},
		{},
	} {
		isolate(t, "tunnel add", "host add")
		code, env, out := run(t, append([]string{"--agent"}, args...)...)
		if code != 4 || env.Error.Code != "refused" {
			t.Errorf("%v: exit %d\n%s", args, code, out)
		}
	}
}

func TestAgentInteractiveTunnelStartIsRefused(t *testing.T) {
	isolate(t, "tunnel add")
	// no -N: an interactive ssh session
	if code, _, out := run(t, "--agent", "tunnel", "add", "shell", "--", "user@host"); code != 0 {
		t.Fatalf("add: %s", out)
	}
	code, env, out := run(t, "--agent", "tunnel", "start", "shell")
	if code != 4 || env.Error.Code != "refused" || env.Error.HumanCommand != "sshman tunnel start shell" {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

func TestAgentErrorCodes(t *testing.T) {
	isolate(t)
	if code, env, out := run(t, "--agent", "tunnel", "stop", "nope"); code != 2 || env.Error.Code != "not_found" {
		t.Errorf("not found: exit %d\n%s", code, out)
	}
	if code, env, out := run(t, "--agent", "tunnel", "list", "--bogus"); code != 2 || env.Error.Code != "usage" {
		t.Errorf("usage: exit %d\n%s", code, out)
	}
}

func TestAgentHostListEmptyIsAnArray(t *testing.T) {
	isolate(t)
	code, env, out := run(t, "--agent", "host", "list")
	if code != 0 || string(bytes.TrimSpace(env.Data)) != "[]" || env.Meta.Total != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

func TestJSONFlagAloneKeepsHumanBehavior(t *testing.T) {
	isolate(t)
	code, _, out := run(t, "--json", "host", "list")
	if code != 0 || !json.Valid([]byte(out)) {
		t.Fatalf("exit %d\n%s", code, out)
	}
	var probe map[string]any
	if json.Unmarshal([]byte(out), &probe) == nil {
		t.Errorf("--json must not wrap in the agent envelope: %s", out)
	}
}
