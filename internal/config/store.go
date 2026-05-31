// @author Seok Kyun. Choi.
// @since 2026-05-30
package config

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// Data types
// ─────────────────────────────────────────────────────────────────────────────

// TunnelEntry is a named SSH tunnel definition (persisted in JSON)
type TunnelEntry struct {
	Env     string   `json:"env,omitempty"`
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// HostEntry mirrors ~/.ssh/config Host block
type HostEntry struct {
	Env          string `json:"env,omitempty"`
	Name         string `json:"name"`
	HostName     string `json:"hostname"`
	User         string `json:"user"`
	Port         string `json:"port"`
	ProxyJump    string `json:"proxy_jump,omitempty"`
	IdentityFile string `json:"identity_file,omitempty"`
}

// Store holds both tunnels and hosts and persists them
type Store struct {
	Environments []string      `json:"environments,omitempty"`
	Tunnels      []TunnelEntry `json:"tunnels"`
	Hosts        []HostEntry   `json:"hosts"`

	configPath string
	sshCfgPath string
}

// ─────────────────────────────────────────────────────────────────────────────
// Paths
// ─────────────────────────────────────────────────────────────────────────────

// DefaultStorePath returns the default config.json path.
func DefaultStorePath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "sshman", "config.json")
}

// DefaultSSHConfigPath returns the default ~/.ssh/config path.
func DefaultSSHConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ssh", "config")
}

// ─────────────────────────────────────────────────────────────────────────────
// Load / Save
// ─────────────────────────────────────────────────────────────────────────────

// LoadStore reads config.json, creating it from ~/.ssh/config on first run.
func LoadStore(configPath, sshCfgPath string) (*Store, error) {
	if configPath == "" {
		configPath = DefaultStorePath()
	}
	if sshCfgPath == "" {
		sshCfgPath = DefaultSSHConfigPath()
	}

	s := &Store{configPath: configPath, sshCfgPath: sshCfgPath}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			s.Environments = defaultEnvironments()
			s.Hosts = loadSSHConfigHosts(sshCfgPath)
			s.Tunnels = DefaultTunnelEntries()
			_ = s.Save()
			return s, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, s); err != nil {
		return nil, err
	}

	s.configPath = configPath
	s.sshCfgPath = sshCfgPath

	if len(s.Environments) == 0 {
		s.Environments = defaultEnvironments()
	}
	return s, nil
}

func (s *Store) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.configPath), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.configPath, data, 0600)
}

// WriteSSHConfig regenerates ~/.ssh/config from s.Hosts.
// It only manages the block between markers; everything else is preserved.
// Host alias is formatted as "<env>-<name>" when env is set, otherwise "<name>".
func (s *Store) WriteSSHConfig() error {
	const begin = "# --- sshman managed hosts begin ---"
	const end   = "# --- sshman managed hosts end ---"

	existing := ""
	if data, err := os.ReadFile(s.sshCfgPath); err == nil {
		existing = string(data)
	}

	before, after := "", ""
	bi := strings.Index(existing, begin)
	ei := strings.Index(existing, end)
	if bi >= 0 && ei >= 0 && ei > bi {
		before = strings.TrimRight(existing[:bi], "\n")
		after  = strings.TrimLeft(existing[ei+len(end):], "\n")
	} else {
		before = strings.TrimRight(existing, "\n")
	}

	var sb strings.Builder
	sb.WriteString(begin + "\n\n")
	sb.WriteString("Host *\n")
	sb.WriteString("    ServerAliveInterval 60\n")
	sb.WriteString("    StrictHostKeyChecking no\n\n")

	for _, h := range s.Hosts {
		sb.WriteString(fmt.Sprintf("Host %s\n", sshAlias(h)))
		if h.HostName != "" {
			sb.WriteString(fmt.Sprintf("    HostName %s\n", h.HostName))
		}
		if h.User != "" {
			sb.WriteString(fmt.Sprintf("    User %s\n", h.User))
		}
		port := h.Port
		if port == "" {
			port = "22"
		}
		sb.WriteString(fmt.Sprintf("    Port %s\n", port))
		if h.ProxyJump != "" {
			sb.WriteString(fmt.Sprintf("    ProxyJump %s\n", h.ProxyJump))
		}
		if h.IdentityFile != "" {
			sb.WriteString(fmt.Sprintf("    IdentityFile %s\n", h.IdentityFile))
		}
		sb.WriteString("\n")
	}
	sb.WriteString(end + "\n")

	var out strings.Builder
	if before != "" {
		out.WriteString(before + "\n\n")
	}
	out.WriteString(sb.String())
	if after != "" {
		out.WriteString("\n" + after)
	}

	if err := os.MkdirAll(filepath.Dir(s.sshCfgPath), 0700); err != nil {
		return err
	}
	return os.WriteFile(s.sshCfgPath, []byte(out.String()), 0600)
}

// SSHAlias returns the SSH config Host alias for the given env and name.
// Format: "<env>-<name>" when env is set, otherwise "<name>".
func SSHAlias(env, name string) string {
	if env != "" {
		return env + "-" + name
	}
	return name
}

func sshAlias(h HostEntry) string {
	return SSHAlias(h.Env, h.Name)
}

// ─────────────────────────────────────────────────────────────────────────────
// CRUD – Tunnels
// ─────────────────────────────────────────────────────────────────────────────

// AddTunnel appends a new tunnel. Name must be unique within the same env.
func (s *Store) AddTunnel(t TunnelEntry) error {
	for _, existing := range s.Tunnels {
		if existing.Env == t.Env && existing.Name == t.Name {
			return fmt.Errorf("터널 이름이 이미 존재합니다: %s", entryLabel(t.Env, t.Name))
		}
	}
	s.addEnvIfNew(t.Env)
	s.Tunnels = append(s.Tunnels, t)
	return s.Save()
}

// UpdateTunnel replaces the tunnel at index. Name must be unique within env (excluding self).
func (s *Store) UpdateTunnel(index int, t TunnelEntry) error {
	if index < 0 || index >= len(s.Tunnels) {
		return fmt.Errorf("잘못된 인덱스")
	}
	for i, existing := range s.Tunnels {
		if existing.Env == t.Env && existing.Name == t.Name && i != index {
			return fmt.Errorf("터널 이름이 이미 존재합니다: %s", entryLabel(t.Env, t.Name))
		}
	}
	s.addEnvIfNew(t.Env)
	s.Tunnels[index] = t
	return s.Save()
}

// DeleteTunnel removes the tunnel at index.
func (s *Store) DeleteTunnel(index int) error {
	if index < 0 || index >= len(s.Tunnels) {
		return fmt.Errorf("잘못된 인덱스")
	}
	s.Tunnels = append(s.Tunnels[:index], s.Tunnels[index+1:]...)
	return s.Save()
}

// ─────────────────────────────────────────────────────────────────────────────
// CRUD – Hosts
// ─────────────────────────────────────────────────────────────────────────────

// AddHost appends a new host. Name must be unique within the same env.
func (s *Store) AddHost(h HostEntry) error {
	for _, existing := range s.Hosts {
		if existing.Env == h.Env && existing.Name == h.Name {
			return fmt.Errorf("호스트 이름이 이미 존재합니다: %s", entryLabel(h.Env, h.Name))
		}
	}
	s.addEnvIfNew(h.Env)
	s.Hosts = append(s.Hosts, h)
	if err := s.Save(); err != nil {
		return err
	}
	return s.WriteSSHConfig()
}

// UpdateHost replaces the host at index. Name must be unique within env (excluding self).
func (s *Store) UpdateHost(index int, h HostEntry) error {
	if index < 0 || index >= len(s.Hosts) {
		return fmt.Errorf("잘못된 인덱스")
	}
	for i, existing := range s.Hosts {
		if existing.Env == h.Env && existing.Name == h.Name && i != index {
			return fmt.Errorf("호스트 이름이 이미 존재합니다: %s", entryLabel(h.Env, h.Name))
		}
	}
	s.addEnvIfNew(h.Env)
	s.Hosts[index] = h
	if err := s.Save(); err != nil {
		return err
	}
	return s.WriteSSHConfig()
}

// DeleteHost removes the host at index.
func (s *Store) DeleteHost(index int) error {
	if index < 0 || index >= len(s.Hosts) {
		return fmt.Errorf("잘못된 인덱스")
	}
	s.Hosts = append(s.Hosts[:index], s.Hosts[index+1:]...)
	if err := s.Save(); err != nil {
		return err
	}
	return s.WriteSSHConfig()
}

// ─────────────────────────────────────────────────────────────────────────────
// SSH config parser (import only, used on first run)
// ─────────────────────────────────────────────────────────────────────────────

func loadSSHConfigHosts(path string) []HostEntry {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var hosts []HostEntry
	var cur *HostEntry

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, " ", 2)
		if len(parts) < 2 {
			continue
		}
		k, v := strings.ToLower(strings.TrimSpace(parts[0])), strings.TrimSpace(parts[1])
		switch k {
		case "host":
			if cur != nil && cur.Name != "*" {
				hosts = append(hosts, *cur)
			}
			cur = &HostEntry{Name: v, Port: "40022"}
		case "hostname":
			if cur != nil { cur.HostName = v }
		case "user":
			if cur != nil { cur.User = v }
		case "port":
			if cur != nil { cur.Port = v }
		case "proxyjump":
			if cur != nil { cur.ProxyJump = v }
		case "identityfile":
			if cur != nil { cur.IdentityFile = v }
		}
	}
	if cur != nil && cur.Name != "*" {
		hosts = append(hosts, *cur)
	}
	return hosts
}

// ─────────────────────────────────────────────────────────────────────────────
// Defaults
// ─────────────────────────────────────────────────────────────────────────────

func defaultEnvironments() []string {
	return []string{"dev", "stage", "prod"}
}

// DefaultTunnelEntries returns the built-in tunnel list for first-run.
func DefaultTunnelEntries() []TunnelEntry {
	return []TunnelEntry{
		{Env: "dev",   Name: "bastion",     Command: "ssh", Args: []string{"-p", "40022", "admin@192.0.2.10"}},
		{Env: "stage", Name: "bastion",     Command: "ssh", Args: []string{"-p", "40022", "admin@192.0.2.20"}},
		{Env: "prod",  Name: "bastion",     Command: "ssh", Args: []string{"-p", "40022", "admin@192.0.2.30"}},
		{Env: "dev",   Name: "config",      Command: "ssh", Args: []string{"-o", "StrictHostKeyChecking=no", "-L", "8888:10.0.0.1:8888", "-p", "40022", "-N", "admin@192.0.2.10"}},
		{Env: "dev",   Name: "vault",       Command: "ssh", Args: []string{"-o", "StrictHostKeyChecking=no", "-L", "18200:10.0.0.1:18200", "-p", "40022", "-N", "admin@192.0.2.10"}},
		{Env: "stage", Name: "vault",       Command: "ssh", Args: []string{"-o", "StrictHostKeyChecking=no", "-L", "18200:10.0.0.2:18200", "-p", "40022", "-N", "admin@192.0.2.20"}},
		{Env: "dev",   Name: "eureka",      Command: "ssh", Args: []string{"-o", "StrictHostKeyChecking=no", "-L", "18761:10.0.0.3:18761", "-p", "40022", "-N", "admin@192.0.2.10"}},
		{Env: "prod",  Name: "eureka",      Command: "ssh", Args: []string{"-o", "StrictHostKeyChecking=no", "-L", "18761:10.0.0.4:18761", "-p", "40022", "-N", "admin@192.0.2.30"}},
		{Env: "dev",   Name: "activemq",    Command: "ssh", Args: []string{"-o", "StrictHostKeyChecking=no", "-L", "8161:10.0.0.8:8161", "-p", "40022", "-N", "admin@192.0.2.10"}},
		{Env: "dev",   Name: "new_eureka",  Command: "ssh", Args: []string{"-o", "StrictHostKeyChecking=no", "-L", "18761:10.0.0.7:18761", "-p", "40022", "-N", "admin@192.0.2.10"}},
		{Env: "dev",   Name: "new_sftp",    Command: "ssh", Args: []string{"-o", "StrictHostKeyChecking=no", "-L", "40022:10.0.0.7:40022", "-p", "40022", "-N", "admin@192.0.2.10"}},
		{Env: "dev",   Name: "config_sftp", Command: "ssh", Args: []string{"-o", "StrictHostKeyChecking=no", "-L", "40022:10.0.0.1:40022", "-p", "40022", "-N", "admin@192.0.2.10"}},
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

// EntryLabel returns a display label combining env and name.
func EntryLabel(env, name string) string {
	return entryLabel(env, name)
}

func entryLabel(env, name string) string {
	if env != "" {
		return "[" + env + "] " + name
	}
	return name
}

// addEnvIfNew appends env to Environments if it is not already present.
func (s *Store) addEnvIfNew(env string) {
	if env == "" {
		return
	}
	for _, e := range s.Environments {
		if e == env {
			return
		}
	}
	s.Environments = append(s.Environments, env)
}
