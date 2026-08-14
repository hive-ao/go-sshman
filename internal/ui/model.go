// @author Seok Kyun. Choi.
// @since 2026-05-30
package ui

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"sshman/internal/config"
	"sshman/internal/keychain"
	"sshman/internal/sshpass"
	"sshman/internal/tunnel"
)

// ─────────────────────────────────────────────────────────────────────────────
// Styles
// ─────────────────────────────────────────────────────────────────────────────

var (
	colorBg     = lipgloss.Color("#1a1b26")
	colorFg     = lipgloss.Color("#c0caf5")
	colorAccent = lipgloss.Color("#7aa2f7")
	colorGreen  = lipgloss.Color("#9ece6a")
	colorRed    = lipgloss.Color("#f7768e")
	colorYellow = lipgloss.Color("#e0af68")
	colorMuted  = lipgloss.Color("#565f89")
	colorBorder = lipgloss.Color("#3b4261")
	colorTitle  = lipgloss.Color("#bb9af7")

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorTitle).
			Background(colorBg).
			Padding(0, 1)

	tabActiveStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(colorAccent).
			Padding(0, 2)

	tabInactiveStyle = lipgloss.NewStyle().
				Foreground(colorMuted).
				Padding(0, 2)

	helpStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent).
			Background(lipgloss.Color("#1f2335"))

	runningBadge = lipgloss.NewStyle().Bold(true).Foreground(colorGreen)
	stoppedBadge = lipgloss.NewStyle().Foreground(colorMuted)
	errorBadge   = lipgloss.NewStyle().Bold(true).Foreground(colorRed)
	envBadge     = lipgloss.NewStyle().Foreground(colorMuted)

	_ = colorBorder
)

// ─────────────────────────────────────────────────────────────────────────────
// Tabs
// ─────────────────────────────────────────────────────────────────────────────

// Tab represents the active top-level tab.
type Tab int

const (
	TabTunnels Tab = iota
	TabHosts
)

// ─────────────────────────────────────────────────────────────────────────────
// List items
// ─────────────────────────────────────────────────────────────────────────────

type tunnelItem struct {
	entry   tunnel.Entry
	process *tunnel.Process
}

func (t tunnelItem) Title() string {
	var badge string
	switch t.process.GetStatus() {
	case tunnel.StatusRunning:
		badge = runningBadge.Render("● ")
	case tunnel.StatusError:
		badge = errorBadge.Render("✗ ")
	default:
		badge = stoppedBadge.Render("○ ")
	}
	tag := ""
	if t.entry.Env != "" {
		tag = envBadge.Render("["+t.entry.Env+"]") + " "
	}
	return badge + tag + t.entry.Name
}

func (t tunnelItem) Description() string {
	full := t.entry.Command + " " + strings.Join(t.entry.Args, " ")
	if len(full) > 72 {
		full = full[:69] + "..."
	}
	status := t.process.GetStatus()
	uptime := ""
	remap := ""
	errText := ""
	if status == tunnel.StatusRunning {
		uptime = "  ⏱ " + t.process.Uptime()
		if ports := t.process.RemappedPorts(); len(ports) > 0 {
			var parts []string
			for old, newp := range ports {
				parts = append(parts, old+"→"+newp)
			}
			remap = "  " + lipgloss.NewStyle().Foreground(colorYellow).Render("⚠ "+strings.Join(parts, ", "))
		}
	} else if status == tunnel.StatusError {
		if msg := t.process.ErrMsg(); msg != "" {
			if len(msg) > 40 {
				msg = msg[:37] + "..."
			}
			errText = "  " + errorBadge.Render("✗ "+msg)
		}
	}
	hint := ""
	if t.entry.IsInteractive() {
		hint = lipgloss.NewStyle().Foreground(colorYellow).Render("  [enter=접속]")
	} else if status == tunnel.StatusRunning && tunnel.ExtractLocalPort(t.entry.Args) != "" {
		hint = lipgloss.NewStyle().Foreground(colorGreen).Render("  [space=중지  o=브라우저]")
	} else {
		hint = lipgloss.NewStyle().Foreground(colorMuted).Render("  [space=토글]")
	}
	return lipgloss.NewStyle().Foreground(colorMuted).Render(full) + uptime + remap + errText + hint
}

func (t tunnelItem) FilterValue() string { return t.entry.Env + " " + t.entry.Name }

type hostItem struct {
	host  config.HostEntry
	index int
}

func (h hostItem) Title() string {
	tag := ""
	if h.host.Env != "" {
		tag = envBadge.Render("["+h.host.Env+"]") + " "
	}
	return lipgloss.NewStyle().Foreground(colorAccent).Render("⬡ ") + tag + h.host.Name
}

func (h hostItem) Description() string {
	parts := []string{}
	addr := h.host.HostName
	if h.host.User != "" {
		addr = h.host.User + "@" + h.host.HostName
	}
	parts = append(parts, addr)
	if h.host.Port != "" && h.host.Port != "22" {
		parts = append(parts, "port:"+h.host.Port)
	}
	if h.host.ProxyJump != "" {
		parts = append(parts, "via:"+h.host.ProxyJump)
	}
	return lipgloss.NewStyle().Foreground(colorMuted).Render(strings.Join(parts, "  "))
}

func (h hostItem) FilterValue() string { return h.host.Env + " " + h.host.Name }

// ─────────────────────────────────────────────────────────────────────────────
// Messages
// ─────────────────────────────────────────────────────────────────────────────

type tickMsg time.Time
type appStatusMsg string

// ─────────────────────────────────────────────────────────────────────────────
// Key map
// ─────────────────────────────────────────────────────────────────────────────

type keyMap struct {
	SwitchTab   key.Binding
	Enter       key.Binding
	Toggle      key.Binding
	OpenBrowser key.Binding
	Add         key.Binding
	Edit        key.Binding
	Delete      key.Binding
	Clone       key.Binding
	ExportSSH   key.Binding
	StopAll     key.Binding
	Help        key.Binding
	Quit        key.Binding
}

var keys = keyMap{
	SwitchTab:   key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "탭전환")),
	Enter:       key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "접속/토글")),
	Toggle:      key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "시작/중지")),
	OpenBrowser: key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "브라우저 열기")),
	Add:         key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "추가")),
	Edit:        key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "수정")),
	Delete:      key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "삭제")),
	Clone:       key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "복제")),
	ExportSSH:   key.NewBinding(key.WithKeys("ctrl+e"), key.WithHelp("ctrl+e", "SSH config 내보내기")),
	StopAll:     key.NewBinding(key.WithKeys("ctrl+k"), key.WithHelp("ctrl+k", "전체중지")),
	Help:        key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "도움말")),
	Quit:        key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "종료")),
}

// ─────────────────────────────────────────────────────────────────────────────
// Model
// ─────────────────────────────────────────────────────────────────────────────

// Model is the root bubbletea model.
type Model struct {
	store         *config.Store
	tunnelMgr     *tunnel.Manager
	activeTab     Tab
	tunnelList    list.Model
	hostList      list.Model
	width, height int

	statusMsg    string
	statusExpiry time.Time

	showHelp bool

	formMode   FormMode
	tunnelForm TunnelForm
	hostForm   HostForm
	confirmDlg ConfirmDialog
	pendingIdx int
}

// NewModel constructs the root model from a loaded Store and an external Manager.
// The caller owns the Manager lifecycle (cleanup on exit).
func NewModel(store *config.Store, mgr *tunnel.Manager) Model {
	tItems := makeTunnelItems(store.Tunnels, mgr)
	hItems := makeHostItems(store.Hosts)

	return Model{
		store:      store,
		tunnelMgr:  mgr,
		activeTab:  TabTunnels,
		tunnelList: newStyledList(tItems, 2),
		hostList:   newStyledList(hItems, 2),
	}
}

func newStyledList(items []list.Item, itemHeight int) list.Model {
	d := list.NewDefaultDelegate()
	d.Styles.SelectedTitle = d.Styles.SelectedTitle.
		Foreground(colorAccent).BorderLeftForeground(colorAccent)
	d.Styles.SelectedDesc = d.Styles.SelectedDesc.
		Foreground(colorFg).BorderLeftForeground(colorAccent)
	d.SetHeight(itemHeight)

	l := list.New(items, d, 0, 0)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(false)
	l.DisableQuitKeybindings()
	return l
}

func makeTunnelItems(entries []config.TunnelEntry, mgr *tunnel.Manager) []list.Item {
	items := make([]list.Item, len(entries))
	for i, e := range entries {
		te := tunnel.Entry{Env: e.Env, Name: e.Name, Command: e.Command, Args: e.Args}
		items[i] = tunnelItem{entry: te, process: mgr.GetOrCreate(te)}
	}
	return items
}

func makeHostItems(hosts []config.HostEntry) []list.Item {
	items := make([]list.Item, len(hosts))
	for i, h := range hosts {
		items[i] = hostItem{host: h, index: i}
	}
	return items
}

// ─────────────────────────────────────────────────────────────────────────────
// Init
// ─────────────────────────────────────────────────────────────────────────────

func (m Model) Init() tea.Cmd {
	return tickCmd()
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// ─────────────────────────────────────────────────────────────────────────────
// Update
// ─────────────────────────────────────────────────────────────────────────────

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// tickMsg는 폼/도움말 오버레이가 떠 있어도 계속 재예약해야 한다. 그렇지 않으면
	// 오버레이가 한 번이라도 열리는 순간 틱 체인이 끊겨 이후 렌더링(uptime 표시 등)이
	// 다시는 갱신되지 않는다. 리스트 항목은 살아있는 *tunnel.Process 포인터를 들고 있어
	// Title()/Description()이 렌더링 시점에 상태를 직접 읽으므로, 여기서 SetItems()로
	// 다시 채울 필요는 없다 — 오히려 필터링 중에 SetItems()를 부르면 bubbles/list가
	// filteredItems를 비우고 재계산 커맨드를 반환하는데 그 커맨드를 버리게 되어,
	// 필터 결과가 매초 사라지는 부작용이 생긴다.
	if _, ok := msg.(tickMsg); ok {
		return m, tickCmd()
	}

	if m.formMode != FormModeNone {
		if km, ok := msg.(tea.KeyMsg); ok {
			return m.updateOverlay(km)
		}
		return m, nil
	}

	if m.showHelp {
		switch msg := msg.(type) {
		case tea.WindowSizeMsg:
			m.width, m.height = msg.Width, msg.Height
			m.resizeLists()
		case tea.KeyMsg:
			if key.Matches(msg, keys.Help) || msg.Type == tea.KeyEsc {
				m.showHelp = false
			}
		}
		return m, nil
	}

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resizeLists()

	case appStatusMsg:
		m.statusMsg = string(msg)
		m.statusExpiry = time.Now().Add(4 * time.Second)

	case tea.KeyMsg:
		if m.activeTab == TabTunnels && m.tunnelList.FilterState() == list.Filtering {
			var c tea.Cmd
			m.tunnelList, c = m.tunnelList.Update(msg)
			return m, c
		}
		if m.activeTab == TabHosts && m.hostList.FilterState() == list.Filtering {
			var c tea.Cmd
			m.hostList, c = m.hostList.Update(msg)
			return m, c
		}

		switch {
		case key.Matches(msg, keys.Quit):
			m.tunnelMgr.StopAll()
			return m, tea.Quit

		case key.Matches(msg, keys.SwitchTab):
			if m.activeTab == TabTunnels {
				m.activeTab = TabHosts
			} else {
				m.activeTab = TabTunnels
			}

		case key.Matches(msg, keys.StopAll):
			running := 0
			for _, e := range m.store.Tunnels {
				if p, ok := m.tunnelMgr.Get(e.Env, e.Name); ok && p.IsRunning() {
					running++
				}
			}
			if running == 0 {
				return m, setStatus("중지할 터널이 없습니다")
			}
			m.formMode = FormModeConfirmStopAll
			m.confirmDlg = newConfirmDialog("전체 중지 확인", fmt.Sprintf("전체 터널 중지 (%d개 실행 중)", running))

		case key.Matches(msg, keys.Help):
			m.showHelp = true
			return m, nil

		// ── SSH config 명시적 내보내기 ────────────────────────────────────────
		case key.Matches(msg, keys.ExportSSH):
			if err := m.store.WriteSSHConfig(); err != nil {
				return m, setStatus("SSH config 내보내기 실패: " + err.Error())
			}
			return m, setStatus("SSH config 내보내기 완료")

		case key.Matches(msg, keys.Add):
			if m.activeTab == TabTunnels {
				m.formMode = FormModeTunnelAdd
				m.tunnelForm = newTunnelForm(nil, -1, m.store.Environments, m.width)
			} else {
				m.formMode = FormModeHostAdd
				m.hostForm = newHostForm(nil, -1, m.store.Environments, m.width)
			}

		case key.Matches(msg, keys.Edit):
			if m.activeTab == TabTunnels {
				if item, ok := m.tunnelList.SelectedItem().(tunnelItem); ok {
					idx := m.tunnelList.Index()
					e := config.TunnelEntry{Env: item.entry.Env, Name: item.entry.Name, Command: item.entry.Command, Args: item.entry.Args}
					m.formMode = FormModeTunnelEdit
					m.tunnelForm = newTunnelForm(&e, idx, m.store.Environments, m.width)
					m.pendingIdx = idx
				}
			} else {
				if item, ok := m.hostList.SelectedItem().(hostItem); ok {
					m.formMode = FormModeHostEdit
					m.hostForm = newHostForm(&item.host, item.index, m.store.Environments, m.width)
					m.pendingIdx = item.index
				}
			}

		case key.Matches(msg, keys.Delete):
			if m.activeTab == TabTunnels {
				if item, ok := m.tunnelList.SelectedItem().(tunnelItem); ok {
					m.pendingIdx = m.tunnelList.Index()
					m.formMode = FormModeConfirmDelete
					m.confirmDlg = newConfirmDialog("삭제 확인", "터널 삭제: "+config.EntryLabel(item.entry.Env, item.entry.Name))
				}
			} else {
				if item, ok := m.hostList.SelectedItem().(hostItem); ok {
					m.pendingIdx = item.index
					m.formMode = FormModeConfirmDelete
					m.confirmDlg = newConfirmDialog("삭제 확인", "호스트 삭제: "+config.EntryLabel(item.host.Env, item.host.Name))
				}
			}

		// ── 복제 ──────────────────────────────────────────────────────────────
		case key.Matches(msg, keys.Clone):
			if m.activeTab == TabTunnels {
				if item, ok := m.tunnelList.SelectedItem().(tunnelItem); ok {
					e := config.TunnelEntry{
						Env:     item.entry.Env,
						Name:    item.entry.Name + "_copy",
						Command: item.entry.Command,
						Args:    append([]string{}, item.entry.Args...),
					}
					m.formMode = FormModeTunnelAdd
					m.tunnelForm = newTunnelForm(&e, -1, m.store.Environments, m.width)
				}
			} else {
				if item, ok := m.hostList.SelectedItem().(hostItem); ok {
					h := config.HostEntry{
						Env:          item.host.Env,
						Name:         item.host.Name + "_copy",
						HostName:     item.host.HostName,
						User:         item.host.User,
						Port:         item.host.Port,
						ProxyJump:    item.host.ProxyJump,
						IdentityFile: item.host.IdentityFile,
					}
					m.formMode = FormModeHostAdd
					m.hostForm = newHostForm(&h, -1, m.store.Environments, m.width)
				}
			}

		case key.Matches(msg, keys.OpenBrowser):
			if m.activeTab == TabTunnels {
				if item, ok := m.tunnelList.SelectedItem().(tunnelItem); ok {
					return m, m.openBrowser(item)
				}
			}

		case key.Matches(msg, keys.Enter), key.Matches(msg, keys.Toggle):
			if m.activeTab == TabHosts {
				if key.Matches(msg, keys.Enter) {
					if item, ok := m.hostList.SelectedItem().(hostItem); ok {
						pwKey := keychain.Key("host", item.host.Env, item.host.Name)
						return m, m.execSSH("ssh", []string{config.SSHAlias(item.host.Env, item.host.Name)}, pwKey)
					}
				}
			} else {
				if item, ok := m.tunnelList.SelectedItem().(tunnelItem); ok {
					name := config.EntryLabel(item.entry.Env, item.entry.Name)
					if item.entry.IsInteractive() {
						pwKey := keychain.Key("tunnel", item.entry.Env, item.entry.Name)
						return m, m.execSSH(item.entry.Command, item.entry.Args, pwKey)
					}
					if item.process.IsRunning() {
						_ = item.process.Stop()
						return m, setStatus("중지: " + name)
					}
					return m, m.startTunnel(item.process)
				}
			}
		}
	}

	var c tea.Cmd
	if m.activeTab == TabTunnels {
		m.tunnelList, c = m.tunnelList.Update(msg)
	} else {
		m.hostList, c = m.hostList.Update(msg)
	}
	return m, c
}

// ─────────────────────────────────────────────────────────────────────────────
// Overlay update (form / confirm)
// ─────────────────────────────────────────────────────────────────────────────

func (m Model) updateOverlay(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.formMode {

	case FormModeTunnelAdd, FormModeTunnelEdit:
		done, cancelled := m.tunnelForm.Update(msg)
		if !done {
			return m, nil
		}
		if cancelled {
			m.formMode = FormModeNone
			return m, nil
		}
		val := m.tunnelForm.Value()
		if val.Name == "" {
			m.tunnelForm.err = "이름을 입력하세요"
			return m, nil
		}
		oldEnv, oldName := "", ""
		if m.formMode == FormModeTunnelEdit {
			if item, ok := m.tunnelList.SelectedItem().(tunnelItem); ok {
				oldEnv, oldName = item.entry.Env, item.entry.Name
			}
		}
		var err error
		if m.formMode == FormModeTunnelAdd {
			err = m.store.AddTunnel(val)
		} else {
			err = m.store.UpdateTunnel(m.pendingIdx, val)
			if p, ok := m.tunnelMgr.Get(val.Env, val.Name); ok {
				_ = p.Stop()
			}
		}
		if err != nil {
			m.tunnelForm.err = err.Error()
			return m, nil
		}
		pwWarning := savePassword("tunnel", oldEnv, oldName, val.Env, val.Name, m.tunnelForm.PasswordValue())
		m.formMode = FormModeNone
		m.rebuildTunnelList()
		status := "저장됨: " + config.EntryLabel(val.Env, val.Name)
		if pwWarning != "" {
			status += " (" + pwWarning + ")"
		}
		return m, setStatus(status)

	case FormModeHostAdd, FormModeHostEdit:
		done, cancelled := m.hostForm.Update(msg)
		if !done {
			return m, nil
		}
		if cancelled {
			m.formMode = FormModeNone
			return m, nil
		}
		val := m.hostForm.Value()
		if val.Name == "" {
			m.hostForm.err = "이름을 입력하세요"
			return m, nil
		}
		oldEnv, oldName := "", ""
		if m.formMode == FormModeHostEdit {
			if item, ok := m.hostList.SelectedItem().(hostItem); ok {
				oldEnv, oldName = item.host.Env, item.host.Name
			}
		}
		var err error
		if m.formMode == FormModeHostAdd {
			err = m.store.AddHost(val)
		} else {
			err = m.store.UpdateHost(m.pendingIdx, val)
		}
		if err != nil {
			m.hostForm.err = err.Error()
			return m, nil
		}
		pwWarning := savePassword("host", oldEnv, oldName, val.Env, val.Name, m.hostForm.PasswordValue())
		m.formMode = FormModeNone
		m.rebuildHostList()
		status := "저장됨: " + config.EntryLabel(val.Env, val.Name)
		if pwWarning != "" {
			status += " (" + pwWarning + ")"
		}
		return m, setStatus(status)

	case FormModeConfirmDelete:
		confirmed, done := m.confirmDlg.Update(msg)
		if !done {
			return m, nil
		}
		m.formMode = FormModeNone
		if !confirmed {
			return m, nil
		}
		if m.activeTab == TabTunnels {
			name := ""
			if item, ok := m.tunnelList.SelectedItem().(tunnelItem); ok {
				name = config.EntryLabel(item.entry.Env, item.entry.Name)
				if p, ok := m.tunnelMgr.Get(item.entry.Env, item.entry.Name); ok {
					_ = p.Stop()
				}
				_ = keychain.Delete(keychain.Key("tunnel", item.entry.Env, item.entry.Name))
			}
			_ = m.store.DeleteTunnel(m.pendingIdx)
			m.rebuildTunnelList()
			return m, setStatus("삭제됨: " + name)
		}
		name := ""
		if item, ok := m.hostList.SelectedItem().(hostItem); ok {
			name = config.EntryLabel(item.host.Env, item.host.Name)
			_ = keychain.Delete(keychain.Key("host", item.host.Env, item.host.Name))
		}
		_ = m.store.DeleteHost(m.pendingIdx)
		m.rebuildHostList()
		return m, setStatus("삭제됨: " + name)

	case FormModeConfirmStopAll:
		confirmed, done := m.confirmDlg.Update(msg)
		if !done {
			return m, nil
		}
		m.formMode = FormModeNone
		if !confirmed {
			return m, nil
		}
		m.tunnelMgr.StopAll()
		m.refreshTunnelList()
		return m, setStatus("전체 터널 중지됨")
	}
	return m, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// SSH execution
// ─────────────────────────────────────────────────────────────────────────────

func (m Model) openBrowser(item tunnelItem) tea.Cmd {
	port := tunnel.ExtractLocalPort(item.entry.Args)
	if port == "" {
		return setStatus("포트 포워딩 터널이 아닙니다: " + item.entry.Name)
	}
	if !item.process.IsRunning() {
		return setStatus("터널을 먼저 시작하세요: " + item.entry.Name)
	}
	// 포트가 재배정된 경우 실제 바인딩된 포트 사용
	if remapped := item.process.RemappedPorts(); len(remapped) > 0 {
		if newPort, ok := remapped[port]; ok {
			port = newPort
		}
	}
	url := "http://localhost:" + port
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
	return setStatus("브라우저 열기: " + url)
}

// savePassword persists the form's password input into the OS keychain.
// When an edit renamed the entry (oldEnv/oldName differ from the saved
// env/name), it migrates the existing secret to the new key so a rename
// without retyping the password doesn't silently lose it. Returns a warning
// to surface in the status line on keychain failure, or "" otherwise.
func savePassword(kind, oldEnv, oldName, newEnv, newName, pw string) string {
	newKey := keychain.Key(kind, newEnv, newName)
	if oldName != "" {
		oldKey := keychain.Key(kind, oldEnv, oldName)
		if oldKey != newKey {
			if existing, ok, _ := keychain.Get(oldKey); ok {
				_ = keychain.Delete(oldKey)
				if pw == "" {
					pw = existing
				}
			}
		}
	}
	if pw == "" {
		return ""
	}
	if err := keychain.Set(newKey, pw); err != nil {
		return "비밀번호 저장 실패: " + err.Error()
	}
	return ""
}

// applyPassword looks up a stored password for pwKey and, when found and
// sshpass is installed, wraps cmdName/args to auto-fill it via SSHPASS.
// When a password is stored but sshpass is missing, the original command is
// returned unchanged along with a warning to surface in the status line —
// the connection still proceeds with a manual password prompt.
func applyPassword(cmdName string, args []string, pwKey string) (finalCmd string, finalArgs, env []string, warning string) {
	pw, ok, _ := keychain.Get(pwKey)
	if !ok {
		return cmdName, args, nil, ""
	}
	if !sshpass.Available() {
		return cmdName, args, nil, "sshpass 미설치: 자동 입력 생략, 직접 입력하세요"
	}
	c, a, e := sshpass.Wrap(cmdName, args, pw)
	return c, a, e, ""
}

func (m Model) execSSH(command string, args []string, pwKey string) tea.Cmd {
	args = withDefaultSSHOption(args, "ConnectTimeout=15")
	cmdName, finalArgs, env, warning := applyPassword(command, args, pwKey)

	cmd := exec.Command(cmdName, finalArgs...)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		msg := "접속 종료"
		if warning != "" {
			msg += " (" + warning + ")"
		}
		return appStatusMsg(msg)
	})
}

// withDefaultSSHOption prepends "-o <option>" unless the key is already present in args.
func withDefaultSSHOption(args []string, option string) []string {
	key := strings.ToLower(strings.SplitN(option, "=", 2)[0])
	for _, a := range args {
		if strings.Contains(strings.ToLower(a), key) {
			return args
		}
	}
	return append([]string{"-o", option}, args...)
}

func (m Model) startTunnel(p *tunnel.Process) tea.Cmd {
	patchedArgs, remapped := tunnel.PatchPortConflicts(p.Entry.Args)
	originalArgs := p.Entry.Args
	p.Entry.Args = patchedArgs
	cmdName, args := p.BuildForegroundArgs()
	p.Entry.Args = originalArgs

	pwKey := keychain.Key("tunnel", p.Entry.Env, p.Entry.Name)
	finalCmd, finalArgs, env, warning := applyPassword(cmdName, args, pwKey)

	cmd := exec.Command(finalCmd, finalArgs...)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		msg := ""
		if tunnel.SocketAlive(p.SocketPath()) {
			p.MarkRunning()
			p.SetRemappedPorts(remapped)
			msg = "터널 시작됨: " + p.Entry.Name
			if len(remapped) > 0 {
				var parts []string
				for old, newp := range remapped {
					parts = append(parts, old+"→"+newp)
				}
				msg += " (포트 재배정: " + strings.Join(parts, ", ") + ")"
			}
		} else {
			errMsg := ""
			if err != nil {
				errMsg = err.Error()
			}
			p.MarkStopped(errMsg)
			if errMsg != "" {
				msg = "실패: " + p.Entry.Name + " (" + errMsg + ")"
			} else {
				msg = "터널 연결 실패: " + p.Entry.Name
			}
		}
		if warning != "" {
			msg += " [" + warning + "]"
		}
		return appStatusMsg(msg)
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

func setStatus(s string) tea.Cmd {
	return func() tea.Msg { return appStatusMsg(s) }
}

func (m *Model) resizeLists() {
	h := m.height - 8
	if h < 4 {
		h = 4
	}
	m.tunnelList.SetSize(m.width-4, h)
	m.hostList.SetSize(m.width-4, h)
}

func (m *Model) refreshTunnelList() {
	m.tunnelList.SetItems(makeTunnelItems(m.store.Tunnels, m.tunnelMgr))
}

func (m *Model) rebuildTunnelList() {
	m.tunnelList.SetItems(makeTunnelItems(m.store.Tunnels, m.tunnelMgr))
}

func (m *Model) rebuildHostList() {
	m.hostList.SetItems(makeHostItems(m.store.Hosts))
}

// ─────────────────────────────────────────────────────────────────────────────
// View
// ─────────────────────────────────────────────────────────────────────────────

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	if m.formMode != FormModeNone {
		return m.overlayView()
	}

	if m.showHelp {
		return m.helpView()
	}

	var sb strings.Builder

	sb.WriteString(titleStyle.Render("  SSH Manager") + "\n")

	tTab := tabInactiveStyle.Render("  Tunnels")
	hTab := tabInactiveStyle.Render("  Hosts")
	if m.activeTab == TabTunnels {
		tTab = tabActiveStyle.Render("  Tunnels")
	} else {
		hTab = tabActiveStyle.Render("  Hosts")
	}
	sb.WriteString(lipgloss.JoinHorizontal(lipgloss.Bottom, tTab, hTab) + "\n\n")

	if m.activeTab == TabTunnels {
		running := 0
		for _, e := range m.store.Tunnels {
			if p, ok := m.tunnelMgr.Get(e.Env, e.Name); ok && p.IsRunning() {
				running++
			}
		}
		total := len(m.store.Tunnels)
		sb.WriteString(fmt.Sprintf("  %s running  %s%s\n",
			runningBadge.Render(fmt.Sprintf("%d/%d", running, total)),
			helpStyle.Render("space/enter=접속·토글  a=추가  e=수정  d=삭제  c=복제  /=필터"),
			filterCountSuffix(m.tunnelList, total),
		))
		sb.WriteString(m.tunnelList.View())
	} else {
		total := len(m.store.Hosts)
		sb.WriteString(fmt.Sprintf("  %s hosts  %s%s\n",
			lipgloss.NewStyle().Foreground(colorAccent).Render(fmt.Sprintf("%d", total)),
			helpStyle.Render("enter=접속  a=추가  e=수정  d=삭제  c=복제  /=필터"),
			filterCountSuffix(m.hostList, total),
		))
		sb.WriteString(m.hostList.View())
	}

	status := ""
	if m.statusMsg != "" && time.Now().Before(m.statusExpiry) {
		status = lipgloss.NewStyle().Foreground(colorYellow).Render("  " + m.statusMsg)
	}
	footer := helpStyle.Render("  tab:탭전환  q:종료  ctrl+k:전체중지  o:브라우저열기  ctrl+e:SSH내보내기  ?:도움말") + status
	sb.WriteString("\n" + footer)

	return lipgloss.NewStyle().Background(colorBg).Width(m.width).Render(sb.String())
}

func (m Model) helpView() string {
	rows := [][2]string{
		{"tab", "탭전환 (Tunnels ↔ Hosts)"},
		{"↑ / ↓", "이동"},
		{"enter", "접속 (bastion·Hosts) / 토글"},
		{"space", "터널 시작/중지"},
		{"o", "브라우저 열기 (실행 중 포트 포워딩)"},
		{"a", "추가"},
		{"e", "수정"},
		{"d", "삭제"},
		{"c", "복제"},
		{"/", "필터링"},
		{"ctrl+e", "SSH config 내보내기"},
		{"ctrl+k", "전체 터널 중지"},
		{"q / ctrl+c", "종료"},
	}
	var sb strings.Builder
	sb.WriteString(formTitleStyle.Render(" 키맵 도움말 ") + "\n\n")
	for _, r := range rows {
		sb.WriteString(formLabelStyle.Render(fmt.Sprintf("%-11s", r[0])) + " " + r[1] + "\n")
	}
	sb.WriteString("\n" + formHelpStyle.Render("  esc / ?  닫기"))
	content := formBoxStyle.Width(m.width - 6).Render(sb.String())

	lines := strings.Count(content, "\n") + 1
	padTop := (m.height - lines) / 2
	if padTop < 0 {
		padTop = 0
	}
	return strings.Repeat("\n", padTop) + content
}

// filterCountSuffix renders "  필터: n/total" while a list filter is active.
func filterCountSuffix(l list.Model, total int) string {
	switch l.FilterState() {
	case list.Filtering, list.FilterApplied:
		return "  " + helpStyle.Render(fmt.Sprintf("필터: %d/%d", len(l.VisibleItems()), total))
	default:
		return ""
	}
}

func (m Model) overlayView() string {
	var content string
	switch m.formMode {
	case FormModeTunnelAdd, FormModeTunnelEdit:
		content = m.tunnelForm.View(m.width)
	case FormModeHostAdd, FormModeHostEdit:
		content = m.hostForm.View(m.width)
	case FormModeConfirmDelete, FormModeConfirmStopAll:
		content = m.confirmDlg.View(m.width)
	}

	lines := strings.Count(content, "\n") + 1
	padTop := (m.height - lines) / 2
	if padTop < 0 {
		padTop = 0
	}
	return strings.Repeat("\n", padTop) + content
}
