// @author Seok Kyun. Choi.
// @since 2026-05-30
package tunnel

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// Status
// ─────────────────────────────────────────────────────────────────────────────

type Status int

const (
	StatusStopped Status = iota
	StatusRunning
	StatusError
)

func (s Status) String() string {
	switch s {
	case StatusRunning:
		return "Running"
	case StatusError:
		return "Error"
	default:
		return "Stopped"
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Entry
// ─────────────────────────────────────────────────────────────────────────────

type Entry struct {
	Env     string
	Name    string
	Command string
	Args    []string
}

// IsInteractive returns true when there is no -N flag (bastion / shell session)
func (e Entry) IsInteractive() bool {
	for _, a := range e.Args {
		if a == "-N" {
			return false
		}
	}
	return true
}

// ─────────────────────────────────────────────────────────────────────────────
// Process
//
// Port-forward tunnels (-N) use SSH ControlMaster strategy:
//   1. tea.ExecProcess runs ssh with -M -S <socket> in the foreground
//      → user can enter password / passphrase normally
//   2. After the foreground command exits, the ControlMaster daemon keeps
//      the socket alive in background via a separate goroutine.
//   3. Status is checked by probing the socket file.
//
// Interactive tunnels (no -N) are handed to tea.ExecProcess directly.
// ─────────────────────────────────────────────────────────────────────────────

type Process struct {
	Entry         Entry
	status        Status
	errMsg        string
	startedAt     time.Time
	socketPath    string
	bgCmd         *exec.Cmd
	remappedPorts map[string]string // old→new port mapping for current session
	mu            sync.Mutex
}

func socketDir() string {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".ssh", "sshman-sockets")
	_ = os.MkdirAll(dir, 0700)
	return dir
}

func (p *Process) SocketPath() string {
	if p.socketPath != "" {
		return p.socketPath
	}
	key := p.Entry.Name
	if p.Entry.Env != "" {
		key = p.Entry.Env + "/" + p.Entry.Name
	}
	safe := strings.NewReplacer("/", "_", " ", "_", ":", "_", "@", "_").Replace(key)
	p.socketPath = filepath.Join(socketDir(), safe+".sock")
	return p.socketPath
}

// BuildForegroundArgs returns the args to use with tea.ExecProcess (foreground auth).
// Adds -M -S <socket> -o ControlPersist=yes so the master stays alive after the
// interactive phase exits.
func (p *Process) BuildForegroundArgs() (string, []string) {
	sock := p.SocketPath()
	extra := []string{
		"-M",
		"-S", sock,
		"-o", "ControlPersist=yes",
		"-o", "StrictHostKeyChecking=no",
		"-o", "ConnectTimeout=15",
	}
	// Rebuild args: strip any existing -o StrictHostKeyChecking=no to avoid dup
	var cleaned []string
	skip := false
	for _, a := range p.Entry.Args {
		if skip {
			skip = false
			continue
		}
		if a == "-o" {
			// keep but don't skip — we prepend ours
		}
		cleaned = append(cleaned, a)
	}
	return p.Entry.Command, append(extra, cleaned...)
}

// MarkRunning is called after tea.ExecProcess completes successfully (socket is up).
func (p *Process) MarkRunning() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status = StatusRunning
	p.startedAt = time.Now()
	p.errMsg = ""
}

// MarkStopped resets state and clears any port remapping.
func (p *Process) MarkStopped(reason string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if reason != "" {
		p.status = StatusError
		p.errMsg = reason
	} else {
		p.status = StatusStopped
		p.errMsg = ""
	}
	p.remappedPorts = nil
}

// SetRemappedPorts stores the old→new port mapping for the current session.
func (p *Process) SetRemappedPorts(m map[string]string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(m) == 0 {
		p.remappedPorts = nil
		return
	}
	cp := make(map[string]string, len(m))
	for k, v := range m {
		cp[k] = v
	}
	p.remappedPorts = cp
}

// RemappedPorts returns a copy of the current port remapping (nil if none).
func (p *Process) RemappedPorts() map[string]string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.remappedPorts) == 0 {
		return nil
	}
	cp := make(map[string]string, len(p.remappedPorts))
	for k, v := range p.remappedPorts {
		cp[k] = v
	}
	return cp
}

// Stop kills the ControlMaster socket.
func (p *Process) Stop() error {
	p.mu.Lock()
	sock := p.SocketPath()
	p.status = StatusStopped
	p.errMsg = ""
	p.remappedPorts = nil
	p.mu.Unlock()

	// Send exit command to ControlMaster
	cmd := exec.Command("ssh",
		"-S", sock,
		"-O", "exit",
		"placeholder", // ssh requires a hostname even for control commands
	)
	_ = cmd.Run()
	// Remove socket file
	_ = os.Remove(sock)
	return nil
}

// GetStatus checks the socket file to determine live status.
func (p *Process) GetStatus() Status {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.status == StatusStopped || p.status == StatusError {
		return p.status
	}

	// Verify socket is still alive
	sock := p.SocketPath()
	if !socketAlive(sock) {
		p.status = StatusStopped
	}
	return p.status
}

// SocketAlive checks if an SSH ControlMaster socket at path is reachable.
func SocketAlive(path string) bool {
	return socketAlive(path)
}

func socketAlive(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	// On Windows, ModeSocket is not reliably set for Unix domain socket files
	if runtime.GOOS != "windows" && info.Mode()&os.ModeSocket == 0 {
		return false
	}
	conn, err := net.DialTimeout("unix", path, 300*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// ExtractLocalPort returns the local port from a -L localport:host:remoteport argument.
func ExtractLocalPort(args []string) string {
	for i, a := range args {
		if a == "-L" && i+1 < len(args) {
			colonIdx := strings.Index(args[i+1], ":")
			if colonIdx > 0 {
				return args[i+1][:colonIdx]
			}
		}
	}
	return ""
}

// FindFreePort returns an available local TCP port.
func FindFreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func isLocalPortFree(port string) bool {
	l, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		return false
	}
	l.Close()
	return true
}

// PatchPortConflicts replaces in-use local ports in -L forwarding args with
// free random ports. Returns the patched args and an old→new port mapping.
func PatchPortConflicts(args []string) ([]string, map[string]string) {
	result := make([]string, len(args))
	copy(result, args)
	remapped := make(map[string]string)
	for i := 1; i < len(result); i++ {
		if result[i-1] != "-L" {
			continue
		}
		colonIdx := strings.Index(result[i], ":")
		if colonIdx < 0 {
			continue
		}
		localPort := result[i][:colonIdx]
		if isLocalPortFree(localPort) {
			continue
		}
		newPort, err := FindFreePort()
		if err != nil {
			continue
		}
		newPortStr := fmt.Sprintf("%d", newPort)
		result[i] = newPortStr + result[i][colonIdx:]
		remapped[localPort] = newPortStr
	}
	return result, remapped
}

func (p *Process) IsRunning() bool {
	return p.GetStatus() == StatusRunning
}

func (p *Process) ErrMsg() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.errMsg
}

func (p *Process) Uptime() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.status != StatusRunning {
		return "-"
	}
	d := time.Since(p.startedAt)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh%dm%ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm%ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

// ─────────────────────────────────────────────────────────────────────────────
// Manager
// ─────────────────────────────────────────────────────────────────────────────

type Manager struct {
	procs map[string]*Process
	mu    sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{procs: make(map[string]*Process)}
}

func (m *Manager) GetOrCreate(e Entry) *Process {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := entryKey(e.Env, e.Name)
	if p, ok := m.procs[key]; ok {
		return p
	}
	p := &Process{Entry: e, status: StatusStopped}
	m.procs[key] = p
	return p
}

// CleanupAllSockets kills and removes every socket file in the sshman socket
// directory. Call at startup to clear stale sockets from previous unclean exits.
func CleanupAllSockets() {
	dir := socketDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		path := filepath.Join(dir, e.Name())
		cmd := exec.Command("ssh", "-S", path, "-O", "exit", "placeholder")
		_ = cmd.Run()
		_ = os.Remove(path)
	}
}

// Get returns the process for the given env and name.
func (m *Manager) Get(env, name string) (*Process, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.procs[entryKey(env, name)]
	return p, ok
}

func entryKey(env, name string) string {
	if env != "" {
		return env + "/" + name
	}
	return name
}

func (m *Manager) StopAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, p := range m.procs {
		_ = p.Stop()
	}
}
