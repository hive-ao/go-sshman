package ui

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"sshman/internal/config"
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
	startingBadge = lipgloss.NewStyle().Bold(true).Foreground(colorYellow)
)

// ─────────────────────────────────────────────────────────────────────────────
// Tabs
// ─────────────────────────────────────────────────────────────────────────────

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
	return badge + t.entry.Name
}

func (t tunnelItem) Description() string {
	full := t.entry.Command + " " + strings.Join(t.entry.Args, " ")
	if len(full) > 72 {
		full = full[:69] + "..."
	}
	uptime := ""
	if t.process.GetStatus() == tunnel.StatusRunning {
		uptime = "  ⏱ " + t.process.Uptime()
	}
	hint := ""
	if t.entry.IsInteractive() {
		hint = lipgloss.NewStyle().Foreground(colorYellow).Render("  [enter=접속]")
	} else if t.process.GetStatus() == tunnel.StatusRunning && tunnel.ExtractLocalPort(t.entry.Args) != "" {
		hint = lipgloss.NewStyle().Foreground(colorGreen).Render("  [space=중지  o=브라우저]")
	} else {
		hint = lipgloss.NewStyle().Foreground(colorMuted).Render("  [space=토글]")
	}
	return lipgloss.NewStyle().Foreground(colorMuted).Render(full) + uptime + hint
}

func (t tunnelItem) FilterValue() string { return t.entry.Name }

type hostItem struct {
	host  config.HostEntry
	index int
}

func (h hostItem) Title() string {
	return lipgloss.NewStyle().Foreground(colorAccent).Render("⬡ ") + h.host.Name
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

func (h hostItem) FilterValue() string { return h.host.Name }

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
	StopAll     key.Binding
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
	StopAll:     key.NewBinding(key.WithKeys("ctrl+k"), key.WithHelp("ctrl+k", "전체중지")),
	Quit:        key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "종료")),
}

// ─────────────────────────────────────────────────────────────────────────────
// Model
// ─────────────────────────────────────────────────────────────────────────────

type Model struct {
	store         *config.Store
	tunnelMgr     *tunnel.Manager
	activeTab     Tab
	tunnelList    list.Model
	hostList      list.Model
	width, height int

	// Status bar
	statusMsg    string
	statusExpiry time.Time

	// Form / dialog overlay
	formMode     FormMode
	tunnelForm   TunnelForm
	hostForm     HostForm
	confirmDlg   ConfirmDialog
	pendingIdx   int // index being edited or deleted
}

func NewModel(store *config.Store) Model {
	mgr := tunnel.NewManager()
	tItems := makeTunnelItems(store.Tunnels, mgr)
	hItems := makeHostItems(store.Hosts)

	tList := newStyledList(tItems, 2)
	hList := newStyledList(hItems, 2)

	return Model{
		store:      store,
		tunnelMgr:  mgr,
		activeTab:  TabTunnels,
		tunnelList: tList,
		hostList:   hList,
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
	l.KeyMap.Quit.SetEnabled(false)
	return l
}

func makeTunnelItems(entries []config.TunnelEntry, mgr *tunnel.Manager) []list.Item {
	items := make([]list.Item, len(entries))
	for i, e := range entries {
		te := tunnel.Entry{Name: e.Name, Command: e.Command, Args: e.Args}
		p := mgr.GetOrCreate(te)
		items[i] = tunnelItem{entry: te, process: p}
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
	// ── overlay form / dialog input ─────────────────────────────────────────
	if m.formMode != FormModeNone {
		if km, ok := msg.(tea.KeyMsg); ok {
			return m.updateOverlay(km)
		}
		return m, nil
	}

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resizeLists()

	case tickMsg:
		m.refreshTunnelList()
		return m, tickCmd()

	case appStatusMsg:
		m.statusMsg = string(msg)
		m.statusExpiry = time.Now().Add(4 * time.Second)

	case tea.KeyMsg:
		// pass-through when filtering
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
		// ── quit ────────────────────────────────────────────────────────────
		case key.Matches(msg, keys.Quit):
			m.tunnelMgr.StopAll()
			return m, tea.Quit

		// ── tab switch ──────────────────────────────────────────────────────
		case key.Matches(msg, keys.SwitchTab):
			if m.activeTab == TabTunnels {
				m.activeTab = TabHosts
			} else {
				m.activeTab = TabTunnels
			}

		// ── stop all ────────────────────────────────────────────────────────
		case key.Matches(msg, keys.StopAll):
			m.tunnelMgr.StopAll()
			m.refreshTunnelList()
			return m, setStatus("전체 터널 중지됨")

		// ── add ─────────────────────────────────────────────────────────────
		case key.Matches(msg, keys.Add):
			if m.activeTab == TabTunnels {
				m.formMode = FormModeTunnelAdd
				m.tunnelForm = newTunnelForm(nil, -1)
			} else {
				m.formMode = FormModeHostAdd
				m.hostForm = newHostForm(nil, -1)
			}

		// ── edit ────────────────────────────────────────────────────────────
		case key.Matches(msg, keys.Edit):
			if m.activeTab == TabTunnels {
				if item, ok := m.tunnelList.SelectedItem().(tunnelItem); ok {
					idx := m.tunnelList.Index()
					e := config.TunnelEntry{
						Name: item.entry.Name, Command: item.entry.Command, Args: item.entry.Args,
					}
					m.formMode = FormModeTunnelEdit
					m.tunnelForm = newTunnelForm(&e, idx)
					m.pendingIdx = idx
				}
			} else {
				if item, ok := m.hostList.SelectedItem().(hostItem); ok {
					m.formMode = FormModeHostEdit
					m.hostForm = newHostForm(&item.host, item.index)
					m.pendingIdx = item.index
				}
			}

		// ── delete ──────────────────────────────────────────────────────────
		case key.Matches(msg, keys.Delete):
			if m.activeTab == TabTunnels {
				if item, ok := m.tunnelList.SelectedItem().(tunnelItem); ok {
					m.pendingIdx = m.tunnelList.Index()
					m.formMode = FormModeConfirmDelete
					m.confirmDlg = newConfirmDialog("터널 삭제: " + item.entry.Name)
				}
			} else {
				if item, ok := m.hostList.SelectedItem().(hostItem); ok {
					m.pendingIdx = item.index
					m.formMode = FormModeConfirmDelete
					m.confirmDlg = newConfirmDialog("호스트 삭제: " + item.host.Name)
				}
			}

		// ── open browser (o) ────────────────────────────────────────────────
		case key.Matches(msg, keys.OpenBrowser):
			if m.activeTab == TabTunnels {
				if item, ok := m.tunnelList.SelectedItem().(tunnelItem); ok {
					return m, m.openBrowser(item)
				}
			}

		// ── enter / space (tunnel toggle / ssh connect) ─────────────────────
		case key.Matches(msg, keys.Enter), key.Matches(msg, keys.Toggle):
			if m.activeTab == TabHosts {
				if key.Matches(msg, keys.Enter) {
					if item, ok := m.hostList.SelectedItem().(hostItem); ok {
						return m, m.execSSH("ssh", []string{item.host.Name})
					}
				}
			} else {
				if item, ok := m.tunnelList.SelectedItem().(tunnelItem); ok {
					name := item.entry.Name
					if item.entry.IsInteractive() {
						// bastion — hand terminal over to SSH
						return m, m.execSSH(item.entry.Command, item.entry.Args)
					}
					// -N 포트포워딩 터널
					if item.process.IsRunning() {
						// 실행 중이면 중지
						_ = item.process.Stop()
						return m, setStatus("중지: " + name)
					}
					// 시작: TUI 일시중단 → 포그라운드로 SSH 인증(패스워드 입력 가능) → ControlMaster 소켓 유지
					return m, m.startTunnel(item.process)
				}
			}
		}
	}

	// delegate to active list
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
		var err error
		if m.formMode == FormModeTunnelAdd {
			err = m.store.AddTunnel(val)
		} else {
			err = m.store.UpdateTunnel(m.pendingIdx, val)
			// stop old process if running
			if p, ok := m.tunnelMgr.Get(val.Name); ok {
				_ = p.Stop()
			}
		}
		if err != nil {
			m.tunnelForm.err = err.Error()
			return m, nil
		}
		m.formMode = FormModeNone
		m.rebuildTunnelList()
		return m, setStatus("저장됨: " + val.Name)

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
		m.formMode = FormModeNone
		m.rebuildHostList()
		return m, setStatus("저장됨: " + val.Name)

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
				name = item.entry.Name
				if p, ok := m.tunnelMgr.Get(name); ok { _ = p.Stop() }
			}
			_ = m.store.DeleteTunnel(m.pendingIdx)
			m.rebuildTunnelList()
			return m, setStatus("삭제됨: " + name)
		}
		name := ""
		if item, ok := m.hostList.SelectedItem().(hostItem); ok {
			name = item.host.Name
		}
		_ = m.store.DeleteHost(m.pendingIdx)
		m.rebuildHostList()
		return m, setStatus("삭제됨: " + name)
	}
	return m, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// SSH execution — tea.ExecProcess suspends TUI, gives full terminal to SSH
// ─────────────────────────────────────────────────────────────────────────────

// openBrowser opens the tunnel's forwarded URL in the system default browser.
func (m Model) openBrowser(item tunnelItem) tea.Cmd {
	port := tunnel.ExtractLocalPort(item.entry.Args)
	if port == "" {
		return setStatus("포트 포워딩 터널이 아닙니다: " + item.entry.Name)
	}
	if !item.process.IsRunning() {
		return setStatus("터널을 먼저 시작하세요: " + item.entry.Name)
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

// execSSH hands the terminal fully to SSH (interactive session or bastion).
func (m Model) execSSH(command string, args []string) tea.Cmd {
	cmd := exec.Command(command, args...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return appStatusMsg("접속 종료")
	})
}

// startTunnel starts a -N port-forward tunnel via ControlMaster.
//
// Flow:
//  1. TUI suspends via tea.ExecProcess
//  2. SSH runs in foreground with -M -S <socket> -o ControlPersist=yes
//     → password / key-passphrase prompts appear normally in the terminal
//  3. SSH connects, writes the socket, then the -N session stays alive
//     in the background (ControlPersist keeps the master running)
//  4. When ExecProcess returns (SSH exits or detaches), we check the socket;
//     if it exists the tunnel is marked Running, otherwise Error.
func (m Model) startTunnel(p *tunnel.Process) tea.Cmd {
	// Patch conflicted local ports with free random ports before starting
	patchedArgs, remapped := tunnel.PatchPortConflicts(p.Entry.Args)
	originalArgs := p.Entry.Args
	p.Entry.Args = patchedArgs
	cmd_name, args := p.BuildForegroundArgs()
	p.Entry.Args = originalArgs // restore immediately after building args

	cmd := exec.Command(cmd_name, args...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		// After the foreground SSH exits, check if ControlMaster socket is alive.
		// With ControlPersist=yes the master keeps running in background.
		if tunnel.SocketAlive(p.SocketPath()) {
			p.MarkRunning()
			msg := "터널 시작됨: " + p.Entry.Name
			if len(remapped) > 0 {
				var parts []string
				for old, newp := range remapped {
					parts = append(parts, old+"→"+newp)
				}
				msg += " (포트 재배정: " + strings.Join(parts, ", ") + ")"
			}
			return appStatusMsg(msg)
		}
		errMsg := ""
		if err != nil {
			errMsg = err.Error()
		}
		p.MarkStopped(errMsg)
		if errMsg != "" {
			return appStatusMsg("실패: " + p.Entry.Name + " (" + errMsg + ")")
		}
		return appStatusMsg("터널 연결 실패: " + p.Entry.Name)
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
	items := makeTunnelItems(m.store.Tunnels, m.tunnelMgr)
	m.tunnelList.SetItems(items)
}

func (m *Model) rebuildTunnelList() {
	items := makeTunnelItems(m.store.Tunnels, m.tunnelMgr)
	m.tunnelList.SetItems(items)
}

func (m *Model) rebuildHostList() {
	items := makeHostItems(m.store.Hosts)
	m.hostList.SetItems(items)
}

// ─────────────────────────────────────────────────────────────────────────────
// View
// ─────────────────────────────────────────────────────────────────────────────

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	// ── overlay ──────────────────────────────────────────────────────────────
	if m.formMode != FormModeNone {
		return m.overlayView()
	}

	var sb strings.Builder

	// title
	sb.WriteString(titleStyle.Render("  SSH Manager") + "\n")

	// tabs
	tTab, hTab := tabInactiveStyle.Render("  Tunnels"), tabInactiveStyle.Render("  Hosts")
	if m.activeTab == TabTunnels {
		tTab = tabActiveStyle.Render("  Tunnels")
	} else {
		hTab = tabActiveStyle.Render("  Hosts")
	}
	sb.WriteString(lipgloss.JoinHorizontal(lipgloss.Bottom, tTab, hTab) + "\n\n")

	// content
	if m.activeTab == TabTunnels {
		running := 0
		for _, e := range m.store.Tunnels {
			if p, ok := m.tunnelMgr.Get(e.Name); ok && p.IsRunning() {
				running++
			}
		}
		total := len(m.store.Tunnels)
		sb.WriteString(fmt.Sprintf("  %s running  %s\n",
			runningBadge.Render(fmt.Sprintf("%d/%d", running, total)),
			helpStyle.Render("space/enter=접속·토글  a=추가  e=수정  d=삭제  /=필터"),
		))
		sb.WriteString(m.tunnelList.View())
	} else {
		sb.WriteString(fmt.Sprintf("  %s hosts  %s\n",
			lipgloss.NewStyle().Foreground(colorAccent).Render(fmt.Sprintf("%d", len(m.store.Hosts))),
			helpStyle.Render("enter=접속  a=추가  e=수정  d=삭제  /=필터"),
		))
		sb.WriteString(m.hostList.View())
	}

	// footer
	status := ""
	if m.statusMsg != "" && time.Now().Before(m.statusExpiry) {
		status = lipgloss.NewStyle().Foreground(colorYellow).Render("  " + m.statusMsg)
	}
	footer := helpStyle.Render("  tab:탭전환  q:종료  ctrl+k:전체중지  o:브라우저열기") + status
	sb.WriteString("\n" + footer)

	return lipgloss.NewStyle().Background(colorBg).Width(m.width).Render(sb.String())
}

func (m Model) overlayView() string {
	var content string
	switch m.formMode {
	case FormModeTunnelAdd, FormModeTunnelEdit:
		content = m.tunnelForm.View(m.width)
	case FormModeHostAdd, FormModeHostEdit:
		content = m.hostForm.View(m.width)
	case FormModeConfirmDelete:
		content = m.confirmDlg.View(m.width)
	}

	// center vertically
	lines := strings.Count(content, "\n") + 1
	padTop := (m.height - lines) / 2
	if padTop < 0 {
		padTop = 0
	}
	return strings.Repeat("\n", padTop) + content
}
