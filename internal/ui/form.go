// @author Seok Kyun. Choi.
// @since 2026-05-30
package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/hive-ao/go-sshman/internal/config"
	"github.com/hive-ao/go-sshman/internal/keychain"
)

// passwordPlaceholder returns the password field placeholder: a hint that a
// password is already stored (never pre-filling the actual secret into the
// form) or the default add-mode hint otherwise.
func passwordPlaceholder(kind, env, name string, editIdx int) string {
	if editIdx >= 0 {
		if _, ok, _ := keychain.Get(keychain.Key(kind, env, name)); ok {
			return "(저장됨 — 변경하려면 새로 입력)"
		}
	}
	return "비밀번호 (선택, sshpass 자동입력)"
}

// ─────────────────────────────────────────────────────────────────────────────
// FormMode
// ─────────────────────────────────────────────────────────────────────────────

// FormMode represents which overlay is currently active.
type FormMode int

const (
	FormModeNone FormMode = iota
	FormModeTunnelAdd
	FormModeTunnelEdit
	FormModeHostAdd
	FormModeHostEdit
	FormModeConfirmDelete
	FormModeConfirmStopAll
)

// ─────────────────────────────────────────────────────────────────────────────
// Shared input builder
// ─────────────────────────────────────────────────────────────────────────────

func makeTextInput(placeholder, val string, width int) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.SetValue(val)
	ti.Width = width
	ti.PromptStyle = lipgloss.NewStyle().Foreground(colorAccent)
	ti.TextStyle = lipgloss.NewStyle().Foreground(colorFg)
	return ti
}

func envPlaceholder(envs []string) string {
	if len(envs) > 0 {
		return "환경 (" + strings.Join(envs, " / ") + ")"
	}
	return "환경 (예: dev)"
}

// clampFieldWidth caps a desired input width so the form box fits within
// termWidth (accounts for border, padding, and the field label).
func clampFieldWidth(desired, termWidth int) int {
	const margin = 22
	max := termWidth - margin
	if max < 20 {
		max = 20
	}
	if desired > max {
		return max
	}
	return desired
}

// ─────────────────────────────────────────────────────────────────────────────
// TunnelForm  (Env / Name / Command / Args)
// ─────────────────────────────────────────────────────────────────────────────

// TunnelForm is the overlay form for adding or editing a tunnel entry.
type TunnelForm struct {
	fields  []textinput.Model
	focused int
	editIdx int // -1 = new
	err     string
}

const (
	tfEnv = iota
	tfName
	tfCommand
	tfArgs
	tfPassword
)

// newTunnelForm creates a TunnelForm pre-filled with t (nil for add).
// width is the current terminal width, used to keep field widths from
// overflowing the form box on narrow terminals.
func newTunnelForm(t *config.TunnelEntry, editIdx int, envs []string, width int) TunnelForm {
	env, name, cmd, args := "", "", "ssh", ""
	if t != nil {
		env = t.Env
		name = t.Name
		cmd = t.Command
		args = strings.Join(t.Args, " ")
	}

	fields := []textinput.Model{
		makeTextInput(envPlaceholder(envs), env, clampFieldWidth(30, width)),
		makeTextInput("터널 이름 (예: vault)", name, clampFieldWidth(40, width)),
		makeTextInput("커맨드 (예: ssh)", cmd, clampFieldWidth(40, width)),
		makeTextInput("인자 (예: -L 8888:10.0.0.1:8888 -p 40022 -N user@host)", args, clampFieldWidth(80, width)),
		makeTextInput(passwordPlaceholder("tunnel", env, name, editIdx), "", clampFieldWidth(40, width)),
	}
	fields[tfEnv].CharLimit = 30
	fields[tfName].CharLimit = 60
	fields[tfCommand].CharLimit = 20
	fields[tfArgs].CharLimit = 300
	fields[tfPassword].CharLimit = 200
	fields[tfPassword].EchoMode = textinput.EchoPassword
	fields[0].Focus()

	return TunnelForm{fields: fields, focused: 0, editIdx: editIdx}
}

func (f *TunnelForm) Update(msg tea.KeyMsg) (done bool, cancelled bool) {
	switch msg.Type {
	case tea.KeyEsc:
		return true, true
	case tea.KeyEnter:
		if f.focused < len(f.fields)-1 {
			f.fields[f.focused].Blur()
			f.focused++
			f.fields[f.focused].Focus()
		} else {
			return true, false
		}
	case tea.KeyTab, tea.KeyDown:
		f.fields[f.focused].Blur()
		f.focused = (f.focused + 1) % len(f.fields)
		f.fields[f.focused].Focus()
	case tea.KeyShiftTab, tea.KeyUp:
		f.fields[f.focused].Blur()
		f.focused = (f.focused - 1 + len(f.fields)) % len(f.fields)
		f.fields[f.focused].Focus()
	default:
		var cmd tea.Cmd
		f.fields[f.focused], cmd = f.fields[f.focused].Update(msg)
		_ = cmd
	}
	return false, false
}

// Value returns the TunnelEntry represented by the form's current input.
func (f *TunnelForm) Value() config.TunnelEntry {
	env := strings.TrimSpace(f.fields[tfEnv].Value())
	name := strings.TrimSpace(f.fields[tfName].Value())
	cmd := strings.TrimSpace(f.fields[tfCommand].Value())
	if cmd == "" {
		cmd = "ssh"
	}
	rawArgs := strings.TrimSpace(f.fields[tfArgs].Value())
	return config.TunnelEntry{Env: env, Name: name, Command: cmd, Args: splitArgs(rawArgs)}
}

// PasswordValue returns the raw password field input (empty = leave stored
// password, if any, untouched).
func (f *TunnelForm) PasswordValue() string {
	return f.fields[tfPassword].Value()
}

func (f *TunnelForm) View(width int) string {
	labels := []string{"환경     ", "이름     ", "커맨드   ", "인자     ", "비밀번호 "}
	var sb strings.Builder
	sb.WriteString(formTitleStyle.Render(" 터널 편집 ") + "\n\n")
	for i, field := range f.fields {
		sb.WriteString(formLabelStyle.Render(labels[i]) + " " + field.View() + "\n\n")
	}
	if f.err != "" {
		sb.WriteString(errorStyle.Render("  ✗ "+f.err) + "\n\n")
	}
	sb.WriteString(formHelpStyle.Render("  tab/↑↓:이동   enter:다음/확인   esc:취소"))
	return formBoxStyle.Width(width - 6).Render(sb.String())
}

// ─────────────────────────────────────────────────────────────────────────────
// HostForm  (Env / Name / HostName / User / Port / ProxyJump / IdentityFile)
// ─────────────────────────────────────────────────────────────────────────────

// HostForm is the overlay form for adding or editing a host entry.
type HostForm struct {
	fields  []textinput.Model
	focused int
	editIdx int
	err     string
}

const (
	hfEnv = iota
	hfName
	hfHostName
	hfUser
	hfPort
	hfProxyJump
	hfIdentityFile
	hfPassword
)

// newHostForm creates a HostForm pre-filled with h (nil for add).
// width is the current terminal width, used to keep field widths from
// overflowing the form box on narrow terminals.
func newHostForm(h *config.HostEntry, editIdx int, envs []string, width int) HostForm {
	env, name, hostname, user, port, proxy, idfile := "", "", "", "", "40022", "", ""
	if h != nil {
		env = h.Env
		name = h.Name
		hostname = h.HostName
		user = h.User
		port = h.Port
		proxy = h.ProxyJump
		idfile = h.IdentityFile
	}

	fields := []textinput.Model{
		makeTextInput(envPlaceholder(envs), env, clampFieldWidth(30, width)),
		makeTextInput("호스트 별칭 (예: bastion)", name, clampFieldWidth(30, width)),
		makeTextInput("IP / 도메인 (예: 10.0.0.7)", hostname, clampFieldWidth(30, width)),
		makeTextInput("유저명 (예: admin)", user, clampFieldWidth(20, width)),
		makeTextInput("포트 (기본 40022)", port, clampFieldWidth(10, width)),
		makeTextInput("ProxyJump (예: dev-bastion)", proxy, clampFieldWidth(30, width)),
		makeTextInput("IdentityFile (예: ~/.ssh/id_rsa)", idfile, clampFieldWidth(40, width)),
		makeTextInput(passwordPlaceholder("host", env, name, editIdx), "", clampFieldWidth(40, width)),
	}
	fields[hfPassword].CharLimit = 200
	fields[hfPassword].EchoMode = textinput.EchoPassword
	fields[0].Focus()

	return HostForm{fields: fields, focused: 0, editIdx: editIdx}
}

func (f *HostForm) Update(msg tea.KeyMsg) (done bool, cancelled bool) {
	switch msg.Type {
	case tea.KeyEsc:
		return true, true
	case tea.KeyEnter:
		if f.focused < len(f.fields)-1 {
			f.fields[f.focused].Blur()
			f.focused++
			f.fields[f.focused].Focus()
		} else {
			return true, false
		}
	case tea.KeyTab, tea.KeyDown:
		f.fields[f.focused].Blur()
		f.focused = (f.focused + 1) % len(f.fields)
		f.fields[f.focused].Focus()
	case tea.KeyShiftTab, tea.KeyUp:
		f.fields[f.focused].Blur()
		f.focused = (f.focused - 1 + len(f.fields)) % len(f.fields)
		f.fields[f.focused].Focus()
	default:
		var cmd tea.Cmd
		f.fields[f.focused], cmd = f.fields[f.focused].Update(msg)
		_ = cmd
	}
	return false, false
}

// Value returns the HostEntry represented by the form's current input.
func (f *HostForm) Value() config.HostEntry {
	port := strings.TrimSpace(f.fields[hfPort].Value())
	if port == "" {
		port = "40022"
	}
	return config.HostEntry{
		Env:          strings.TrimSpace(f.fields[hfEnv].Value()),
		Name:         strings.TrimSpace(f.fields[hfName].Value()),
		HostName:     strings.TrimSpace(f.fields[hfHostName].Value()),
		User:         strings.TrimSpace(f.fields[hfUser].Value()),
		Port:         port,
		ProxyJump:    strings.TrimSpace(f.fields[hfProxyJump].Value()),
		IdentityFile: strings.TrimSpace(f.fields[hfIdentityFile].Value()),
	}
}

// PasswordValue returns the raw password field input (empty = leave stored
// password, if any, untouched).
func (f *HostForm) PasswordValue() string {
	return f.fields[hfPassword].Value()
}

func (f *HostForm) View(width int) string {
	labels := []string{
		"환경         ",
		"별칭         ",
		"HostName     ",
		"User         ",
		"Port         ",
		"ProxyJump    ",
		"IdentityFile ",
		"비밀번호     ",
	}
	var sb strings.Builder
	sb.WriteString(formTitleStyle.Render(" 호스트 편집 ") + "\n\n")
	for i, field := range f.fields {
		sb.WriteString(formLabelStyle.Render(labels[i]) + " " + field.View() + "\n\n")
	}
	if f.err != "" {
		sb.WriteString(errorStyle.Render("  ✗ "+f.err) + "\n\n")
	}
	sb.WriteString(formHelpStyle.Render("  tab/↑↓:이동   enter:다음/확인   esc:취소"))
	return formBoxStyle.Width(width - 6).Render(sb.String())
}

// ─────────────────────────────────────────────────────────────────────────────
// Confirm Dialog
// ─────────────────────────────────────────────────────────────────────────────

// ConfirmDialog is a yes/no prompt overlay.
type ConfirmDialog struct {
	title   string
	message string
	focused int // 0=yes, 1=no
}

func newConfirmDialog(title, msg string) ConfirmDialog {
	return ConfirmDialog{title: title, message: msg, focused: 1}
}

func (d *ConfirmDialog) Update(msg tea.KeyMsg) (confirmed bool, done bool) {
	switch msg.Type {
	case tea.KeyEsc:
		return false, true
	case tea.KeyLeft, tea.KeyRight, tea.KeyTab:
		d.focused = 1 - d.focused
	case tea.KeyEnter:
		return d.focused == 0, true
	}
	switch msg.String() {
	case "y", "Y":
		return true, true
	case "n", "N", "q":
		return false, true
	}
	return false, false
}

func (d *ConfirmDialog) View(width int) string {
	yes := "  예  "
	no := "  아니오  "
	if d.focused == 0 {
		yes = selectedStyle.Render("[ 예 ]")
		no = formHelpStyle.Render("  아니오  ")
	} else {
		yes = formHelpStyle.Render("  예  ")
		no = selectedStyle.Render("[ 아니오 ]")
	}
	body := d.message + "\n\n" + yes + "   " + no
	return formBoxStyle.
		Width(width - 6).
		BorderForeground(colorRed).
		Render(formTitleStyle.Render(" "+d.title+" ") + "\n\n" + errorStyle.Render(body))
}

// ─────────────────────────────────────────────────────────────────────────────
// Form styles
// ─────────────────────────────────────────────────────────────────────────────

var (
	formBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorAccent).
			Padding(1, 2).
			Margin(1, 2)

	formTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorTitle)

	formLabelStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	formHelpStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	errorStyle = lipgloss.NewStyle().
			Foreground(colorRed)
)

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

// splitArgs splits a shell-like argument string respecting quoted strings.
func splitArgs(s string) []string {
	var args []string
	var cur strings.Builder
	inQ := false
	qc := rune(0)
	for _, r := range s {
		switch {
		case inQ && r == qc:
			inQ = false
		case !inQ && (r == '"' || r == '\''):
			inQ = true
			qc = r
		case !inQ && r == ' ':
			if cur.Len() > 0 {
				args = append(args, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args
}
