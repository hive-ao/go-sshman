package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"sshman/internal/config"
)

// ─────────────────────────────────────────────────────────────────────────────
// FormMode
// ─────────────────────────────────────────────────────────────────────────────

type FormMode int

const (
	FormModeNone FormMode = iota
	FormModeTunnelAdd
	FormModeTunnelEdit
	FormModeHostAdd
	FormModeHostEdit
	FormModeConfirmDelete
)

// ─────────────────────────────────────────────────────────────────────────────
// TunnelForm  (Name / Command / Args)
// ─────────────────────────────────────────────────────────────────────────────

type TunnelForm struct {
	fields  []textinput.Model
	focused int
	editIdx int // -1 = new
	err     string
}

const (
	tfName = iota
	tfCommand
	tfArgs
)

func newTunnelForm(t *config.TunnelEntry, editIdx int) TunnelForm {
	makeInput := func(placeholder string, val string, w int) textinput.Model {
		ti := textinput.New()
		ti.Placeholder = placeholder
		ti.SetValue(val)
		ti.Width = w
		ti.PromptStyle = lipgloss.NewStyle().Foreground(colorAccent)
		ti.TextStyle = lipgloss.NewStyle().Foreground(colorFg)
		return ti
	}

	name, cmd, args := "", "ssh", ""
	if t != nil {
		name = t.Name
		cmd = t.Command
		args = strings.Join(t.Args, " ")
	}

	fields := []textinput.Model{
		makeInput("터널 이름 (예: DEV_vault)", name, 40),
		makeInput("커맨드 (예: ssh)", cmd, 40),
		makeInput("인자 (예: -o StrictHostKeyChecking=no -L 8888:10.0.0.1:8888 -p 40022 -N user@host)", args, 80),
	}
	fields[0].Focus()
	fields[0].CharLimit = 60
	fields[1].CharLimit = 20
	fields[2].CharLimit = 300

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

func (f *TunnelForm) Value() config.TunnelEntry {
	name := strings.TrimSpace(f.fields[tfName].Value())
	cmd  := strings.TrimSpace(f.fields[tfCommand].Value())
	if cmd == "" {
		cmd = "ssh"
	}
	rawArgs := strings.TrimSpace(f.fields[tfArgs].Value())
	args := splitArgs(rawArgs)
	return config.TunnelEntry{Name: name, Command: cmd, Args: args}
}

func (f *TunnelForm) View(width int) string {
	labels := []string{"이름     ", "커맨드   ", "인자     "}
	var sb strings.Builder
	sb.WriteString(formTitleStyle.Render(" 터널 편집 ") + "\n\n")
	for i, field := range f.fields {
		label := formLabelStyle.Render(labels[i])
		sb.WriteString(label + " " + field.View() + "\n\n")
	}
	if f.err != "" {
		sb.WriteString(errorStyle.Render("  ✗ " + f.err) + "\n\n")
	}
	sb.WriteString(formHelpStyle.Render("  tab/↑↓:이동   enter:다음/확인   esc:취소"))
	return formBoxStyle.Width(width - 6).Render(sb.String())
}

// ─────────────────────────────────────────────────────────────────────────────
// HostForm  (Name / HostName / User / Port / ProxyJump / IdentityFile)
// ─────────────────────────────────────────────────────────────────────────────

type HostForm struct {
	fields  []textinput.Model
	focused int
	editIdx int
	err     string
}

const (
	hfName = iota
	hfHostName
	hfUser
	hfPort
	hfProxyJump
	hfIdentityFile
)

func newHostForm(h *config.HostEntry, editIdx int) HostForm {
	makeInput := func(placeholder string, val string, w int) textinput.Model {
		ti := textinput.New()
		ti.Placeholder = placeholder
		ti.SetValue(val)
		ti.Width = w
		ti.PromptStyle = lipgloss.NewStyle().Foreground(colorAccent)
		ti.TextStyle = lipgloss.NewStyle().Foreground(colorFg)
		return ti
	}

	name, hostname, user, port, proxy, idfile := "", "", "", "40022", "", ""
	if h != nil {
		name     = h.Name
		hostname = h.HostName
		user     = h.User
		port     = h.Port
		proxy    = h.ProxyJump
		idfile   = h.IdentityFile
	}

	fields := []textinput.Model{
		makeInput("호스트 별칭 (예: dev)", name, 30),
		makeInput("IP / 도메인 (예: 10.0.0.7)", hostname, 30),
		makeInput("유저명 (예: admin)", user, 20),
		makeInput("포트 (기본 40022)", port, 10),
		makeInput("ProxyJump (예: bastion-dev)", proxy, 30),
		makeInput("IdentityFile (예: ~/.ssh/id_rsa)", idfile, 40),
	}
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

func (f *HostForm) Value() config.HostEntry {
	port := strings.TrimSpace(f.fields[hfPort].Value())
	if port == "" {
		port = "40022"
	}
	return config.HostEntry{
		Name:         strings.TrimSpace(f.fields[hfName].Value()),
		HostName:     strings.TrimSpace(f.fields[hfHostName].Value()),
		User:         strings.TrimSpace(f.fields[hfUser].Value()),
		Port:         port,
		ProxyJump:    strings.TrimSpace(f.fields[hfProxyJump].Value()),
		IdentityFile: strings.TrimSpace(f.fields[hfIdentityFile].Value()),
	}
}

func (f *HostForm) View(width int) string {
	labels := []string{
		"별칭        ",
		"HostName    ",
		"User        ",
		"Port        ",
		"ProxyJump   ",
		"IdentityFile",
	}
	var sb strings.Builder
	sb.WriteString(formTitleStyle.Render(" 호스트 편집 ") + "\n\n")
	for i, field := range f.fields {
		label := formLabelStyle.Render(labels[i])
		sb.WriteString(label + " " + field.View() + "\n\n")
	}
	if f.err != "" {
		sb.WriteString(errorStyle.Render("  ✗ " + f.err) + "\n\n")
	}
	sb.WriteString(formHelpStyle.Render("  tab/↑↓:이동   enter:다음/확인   esc:취소"))
	return formBoxStyle.Width(width - 6).Render(sb.String())
}

// ─────────────────────────────────────────────────────────────────────────────
// Confirm Dialog
// ─────────────────────────────────────────────────────────────────────────────

type ConfirmDialog struct {
	message string
	focused int // 0=yes, 1=no
}

func newConfirmDialog(msg string) ConfirmDialog {
	return ConfirmDialog{message: msg, focused: 1}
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
	no  := "  아니오  "
	if d.focused == 0 {
		yes = selectedStyle.Render("[ 예 ]")
		no  = formHelpStyle.Render("  아니오  ")
	} else {
		yes = formHelpStyle.Render("  예  ")
		no  = selectedStyle.Render("[ 아니오 ]")
	}
	body := d.message + "\n\n" + yes + "   " + no
	return formBoxStyle.
		Width(width - 6).
		BorderForeground(colorRed).
		Render(formTitleStyle.Render(" 삭제 확인 ") + "\n\n" + errorStyle.Render(body))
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

// splitArgs splits a shell-like argument string respecting quoted strings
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
