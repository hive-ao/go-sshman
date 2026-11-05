// @author Seok Kyun. Choi.
// @since 2026-11-05

// Package agentmode is sshman's non-interactive contract for scripts and AI
// agents (sshman-mcp): "--agent" prints the hive CLI envelope
//
//	{"status":"success","data":…,"meta":{"total":N}}
//	{"status":"error","error":{"code","message","human_command"}}
//
// never prompts and never waits on a terminal, and closes what must not run
// unattended. The commands themselves are unchanged: Run captures what they
// print and wraps it, so human output and --output stay as they were.
//
// What agent mode closes (see Policy):
//   - interactive sessions (the TUI, "host connect", an interactive tunnel's
//     "tunnel start") — they need a terminal and run an arbitrary ssh session;
//   - "--ask-password" — there is nobody to type it;
//   - add/edit/rm and "config export-ssh" — a tunnel entry carries its own
//     command (--command) that "tunnel start" later runs, so letting an agent
//     write entries is arbitrary command execution, and rm also drops the
//     stored password. They open only when a person lists them in the shared
//     allow file (~/.config/hive-cli/allow.yaml, key "sshman").
package agentmode

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/hive-ao/go-sshman/internal/allow"
)

// Error codes. They match the other hive CLIs' --agent contract.
const (
	CodeUsage      = "usage"
	CodeNotFound   = "not_found"
	CodeFailed     = "failed"
	CodeRefused    = "refused"
	CodeNotAllowed = "not_allowed"
)

// exitCodes maps an error code to the process exit code.
var exitCodes = map[string]int{
	CodeUsage: 2, CodeNotFound: 2, CodeFailed: 1, CodeRefused: 4, CodeNotAllowed: 4,
}

// Error is a failure with an agent-mode code. HumanCommand, when set, is a
// command a person can run in their own terminal to do what was refused.
type Error struct {
	Code         string
	Message      string
	HumanCommand string
}

func (e *Error) Error() string { return e.Message }

// Refused is an action agent mode never performs.
func Refused(message, humanCommand string) error {
	return &Error{Code: CodeRefused, Message: message, HumanCommand: humanCommand}
}

// Usage is a wrong flag or argument.
func Usage(message string) error { return &Error{Code: CodeUsage, Message: message} }

// closedOps are the commands (cobra path without the root) that agent mode
// runs only when the allow file lists them, with why each is closed.
var closedOps = map[string]string{
	"tunnel add":        "터널 항목은 실행할 명령을 담고 있어(--command) 이후 tunnel start가 그것을 실행한다",
	"tunnel edit":       "터널 항목의 실행 명령·인자를 바꾸면 이후 tunnel start가 그것을 실행한다",
	"tunnel rm":         "터널 항목과 저장된 비밀번호가 사라진다",
	"host add":          "~/.ssh/config로 내보내지는 호스트 항목(ProxyJump 등)을 만든다",
	"host edit":         "~/.ssh/config로 내보내지는 호스트 항목을 바꾼다",
	"host rm":           "호스트 항목과 저장된 비밀번호가 사라진다",
	"config export-ssh": "~/.ssh/config를 덮어쓴다",
}

// refusedOps are never run in agent mode: they need a terminal.
var refusedOps = map[string]string{
	"":             "TUI는 터미널이 필요합니다",
	"tui":          "TUI는 터미널이 필요합니다",
	"host connect": "SSH 접속은 터미널이 필요한 대화형 세션입니다",
}

// Policy checks a command (cobra path without the root, e.g. "tunnel rm")
// against agent mode's rules. askPassword is whether --ask-password was set.
func Policy(op string, askPassword bool) error {
	if why, ok := refusedOps[op]; ok {
		return Refused(why, humanCommand(op))
	}
	if askPassword {
		return Refused("--ask-password는 비밀번호를 입력할 사람이 필요합니다", humanCommand(op))
	}
	if why, ok := closedOps[op]; ok {
		if err := allow.Check(op, why); err != nil {
			var na *allow.NotAllowedError
			if errors.As(err, &na) {
				return &Error{Code: CodeNotAllowed, Message: na.Error(), HumanCommand: humanCommand(op)}
			}
			return &Error{Code: CodeFailed, Message: err.Error()}
		}
	}
	return nil
}

func humanCommand(op string) string {
	if op == "" {
		return "sshman"
	}
	return "sshman " + op
}

var enabled bool

// Enable switches the process into agent mode (root PersistentPreRunE).
func Enable() { enabled = true }

// Enabled reports whether this run is in agent mode.
func Enabled() bool { return enabled }

// Requested reports whether args ask for agent mode. It scans before cobra
// parses flags, because cobra's own parse errors must also come back as an
// envelope. Arguments after "--" are ssh arguments, not sshman flags.
func Requested(args []string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if a == "--agent" || a == "--agent=true" {
			return true
		}
	}
	return false
}

// classify maps a command error to an agent code.
func classify(err error) *Error {
	var ae *Error
	if errors.As(err, &ae) {
		return ae
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "찾을 수 없습니다"):
		return &Error{Code: CodeNotFound, Message: msg}
	case strings.HasPrefix(msg, "unknown ") || strings.HasPrefix(msg, "required flag") ||
		strings.HasPrefix(msg, "accepts ") || strings.HasPrefix(msg, "requires at least") ||
		strings.HasPrefix(msg, "invalid argument") || strings.HasPrefix(msg, "flag needs") ||
		strings.Contains(msg, "필요합니다") || strings.Contains(msg, "필수입니다"):
		return &Error{Code: CodeUsage, Message: msg}
	}
	return &Error{Code: CodeFailed, Message: msg}
}

type envelope struct {
	Status string     `json:"status"`
	Data   any        `json:"data,omitempty"`
	Meta   *meta      `json:"meta,omitempty"`
	Error  *errorBody `json:"error,omitempty"`
}

type meta struct {
	Total int `json:"total"`
}

type errorBody struct {
	Code         string `json:"code"`
	Message      string `json:"message"`
	HumanCommand string `json:"human_command,omitempty"`
}

func encode(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

// Run runs fn with stdout captured and stdin closed, then writes the
// envelope to the real stdout and returns the exit code. Output that is
// valid JSON (the list commands under --output json) becomes data as is;
// anything else becomes {"message": "…"}. stdin is /dev/null so a prompt
// fails at once instead of waiting for a person.
func Run(fn func() error) int {
	realOut, realIn := os.Stdout, os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		encode(realOut, envelope{Status: "error", Error: &errorBody{Code: CodeFailed, Message: err.Error()}})
		return exitCodes[CodeFailed]
	}
	null, nerr := os.Open(os.DevNull)
	if nerr == nil {
		os.Stdin = null
	}
	os.Stdout = w
	done := make(chan []byte)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.Bytes()
	}()

	runErr := fn()
	enabled = false

	_ = w.Close()
	captured := <-done
	os.Stdout, os.Stdin = realOut, realIn
	if null != nil {
		_ = null.Close()
	}
	_ = r.Close()

	if runErr != nil {
		ae := classify(runErr)
		encode(realOut, envelope{Status: "error", Error: &errorBody{Code: ae.Code, Message: ae.Message, HumanCommand: ae.HumanCommand}})
		return exitCodes[ae.Code]
	}
	text := strings.TrimSpace(string(captured))
	env := envelope{Status: "success"}
	var raw json.RawMessage
	if text != "" && json.Unmarshal([]byte(text), &raw) == nil {
		env.Data = raw
		var arr []json.RawMessage
		if json.Unmarshal(raw, &arr) == nil {
			env.Meta = &meta{Total: len(arr)}
		}
	} else {
		env.Data = map[string]string{"message": text}
	}
	encode(realOut, env)
	return 0
}
