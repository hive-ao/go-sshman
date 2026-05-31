// @author Seok Kyun. Choi.
// @since 2026-05-30
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newTestStore creates a Store backed by temp files for testing.
func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	return &Store{
		Environments: []string{"dev", "stage", "prod"},
		configPath:   filepath.Join(dir, "config.json"),
		sshCfgPath:   filepath.Join(dir, "ssh_config"),
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// AddTunnel — (env, name) 중복 제한
// ─────────────────────────────────────────────────────────────────────────────

func TestAddTunnel_SameEnvSameName_Error(t *testing.T) {
	s := newTestStore(t)
	if err := s.AddTunnel(TunnelEntry{Env: "dev", Name: "vault", Command: "ssh"}); err != nil {
		t.Fatalf("first add failed: %v", err)
	}
	if err := s.AddTunnel(TunnelEntry{Env: "dev", Name: "vault", Command: "ssh"}); err == nil {
		t.Error("expected error for duplicate (env, name)")
	}
}

func TestAddTunnel_DifferentEnvSameName_OK(t *testing.T) {
	s := newTestStore(t)
	if err := s.AddTunnel(TunnelEntry{Env: "dev", Name: "vault", Command: "ssh"}); err != nil {
		t.Fatalf("dev/vault: %v", err)
	}
	if err := s.AddTunnel(TunnelEntry{Env: "prod", Name: "vault", Command: "ssh"}); err != nil {
		t.Errorf("prod/vault should succeed across envs: %v", err)
	}
}

func TestAddTunnel_SameEnvDifferentName_OK(t *testing.T) {
	s := newTestStore(t)
	if err := s.AddTunnel(TunnelEntry{Env: "dev", Name: "vault", Command: "ssh"}); err != nil {
		t.Fatalf("dev/vault: %v", err)
	}
	if err := s.AddTunnel(TunnelEntry{Env: "dev", Name: "eureka", Command: "ssh"}); err != nil {
		t.Errorf("dev/eureka should succeed: %v", err)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// UpdateTunnel — (env, name) 중복 제한
// ─────────────────────────────────────────────────────────────────────────────

func TestUpdateTunnel_SelfRename_OK(t *testing.T) {
	s := newTestStore(t)
	_ = s.AddTunnel(TunnelEntry{Env: "dev", Name: "vault", Command: "ssh"})
	if err := s.UpdateTunnel(0, TunnelEntry{Env: "dev", Name: "vault", Command: "ssh", Args: []string{"-N"}}); err != nil {
		t.Errorf("self-update should succeed: %v", err)
	}
}

func TestUpdateTunnel_ConflictWithOther_Error(t *testing.T) {
	s := newTestStore(t)
	_ = s.AddTunnel(TunnelEntry{Env: "dev", Name: "vault", Command: "ssh"})
	_ = s.AddTunnel(TunnelEntry{Env: "dev", Name: "eureka", Command: "ssh"})
	if err := s.UpdateTunnel(1, TunnelEntry{Env: "dev", Name: "vault", Command: "ssh"}); err == nil {
		t.Error("expected conflict error when renaming to existing (env, name)")
	}
}

func TestUpdateTunnel_EnvChange_OK(t *testing.T) {
	s := newTestStore(t)
	_ = s.AddTunnel(TunnelEntry{Env: "dev", Name: "vault", Command: "ssh"})
	_ = s.AddTunnel(TunnelEntry{Env: "prod", Name: "vault", Command: "ssh"})
	// rename dev/vault → stage/vault: no conflict
	if err := s.UpdateTunnel(0, TunnelEntry{Env: "stage", Name: "vault", Command: "ssh"}); err != nil {
		t.Errorf("env change should succeed: %v", err)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// AddHost — (env, name) 중복 제한
// ─────────────────────────────────────────────────────────────────────────────

func TestAddHost_SameEnvSameName_Error(t *testing.T) {
	s := newTestStore(t)
	h := HostEntry{Env: "dev", Name: "bastion", HostName: "1.2.3.4", User: "admin", Port: "22"}
	if err := s.AddHost(h); err != nil {
		t.Fatalf("first add failed: %v", err)
	}
	if err := s.AddHost(h); err == nil {
		t.Error("expected error for duplicate (env, name)")
	}
}

func TestAddHost_DifferentEnvSameName_OK(t *testing.T) {
	s := newTestStore(t)
	if err := s.AddHost(HostEntry{Env: "dev", Name: "bastion", HostName: "1.1.1.1", User: "admin", Port: "22"}); err != nil {
		t.Fatalf("dev/bastion: %v", err)
	}
	if err := s.AddHost(HostEntry{Env: "prod", Name: "bastion", HostName: "2.2.2.2", User: "admin", Port: "22"}); err != nil {
		t.Errorf("prod/bastion should succeed across envs: %v", err)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// sshAlias
// ─────────────────────────────────────────────────────────────────────────────

func TestSSHAlias_WithEnv(t *testing.T) {
	got := sshAlias(HostEntry{Env: "dev", Name: "bastion"})
	if got != "dev-bastion" {
		t.Errorf("got %q, want %q", got, "dev-bastion")
	}
}

func TestSSHAlias_WithoutEnv(t *testing.T) {
	got := sshAlias(HostEntry{Env: "", Name: "bastion"})
	if got != "bastion" {
		t.Errorf("got %q, want %q", got, "bastion")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// addEnvIfNew
// ─────────────────────────────────────────────────────────────────────────────

func TestAddEnvIfNew_NewEnv(t *testing.T) {
	s := newTestStore(t)
	s.Environments = []string{"dev"}
	s.addEnvIfNew("prod")
	if len(s.Environments) != 2 || s.Environments[1] != "prod" {
		t.Errorf("expected [dev prod], got %v", s.Environments)
	}
}

func TestAddEnvIfNew_ExistingEnv(t *testing.T) {
	s := newTestStore(t)
	s.Environments = []string{"dev", "prod"}
	s.addEnvIfNew("dev")
	if len(s.Environments) != 2 {
		t.Errorf("should not add duplicate, got %v", s.Environments)
	}
}

func TestAddEnvIfNew_EmptyEnv(t *testing.T) {
	s := newTestStore(t)
	s.Environments = []string{"dev"}
	s.addEnvIfNew("")
	if len(s.Environments) != 1 {
		t.Errorf("should not add empty env, got %v", s.Environments)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// LoadStore — Environments 초기화
// ─────────────────────────────────────────────────────────────────────────────

func TestLoadStore_InitializesDefaultEnvironments(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"tunnels":[],"hosts":[]}`), 0600); err != nil {
		t.Fatal(err)
	}

	s, err := LoadStore(cfgPath, filepath.Join(dir, "ssh_config"))
	if err != nil {
		t.Fatalf("LoadStore: %v", err)
	}

	want := map[string]bool{"dev": true, "stage": true, "prod": true}
	for _, e := range s.Environments {
		delete(want, e)
	}
	if len(want) > 0 {
		t.Errorf("missing default environments: %v", want)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// WriteSSHConfig — SSH alias 형식
// ─────────────────────────────────────────────────────────────────────────────

func TestWriteSSHConfig_AliasWithEnv(t *testing.T) {
	s := newTestStore(t)
	s.Hosts = []HostEntry{
		{Env: "dev", Name: "bastion", HostName: "1.2.3.4", User: "admin", Port: "22"},
	}
	if err := s.WriteSSHConfig(); err != nil {
		t.Fatalf("WriteSSHConfig: %v", err)
	}
	content := readFile(t, s.sshCfgPath)
	if !strings.Contains(content, "Host dev-bastion") {
		t.Errorf("expected 'Host dev-bastion' in:\n%s", content)
	}
}

func TestWriteSSHConfig_AliasWithoutEnv(t *testing.T) {
	s := newTestStore(t)
	s.Hosts = []HostEntry{
		{Env: "", Name: "bastion", HostName: "1.2.3.4", User: "admin", Port: "22"},
	}
	if err := s.WriteSSHConfig(); err != nil {
		t.Fatalf("WriteSSHConfig: %v", err)
	}
	content := readFile(t, s.sshCfgPath)
	if !strings.Contains(content, "Host bastion") {
		t.Errorf("expected 'Host bastion' in:\n%s", content)
	}
	if strings.Contains(content, "Host -bastion") {
		t.Error("should not produce 'Host -bastion' when env is empty")
	}
}

func TestWriteSSHConfig_PreservesExternalContent(t *testing.T) {
	s := newTestStore(t)
	existing := "# my personal config\nHost personal\n    HostName 9.9.9.9\n"
	if err := os.WriteFile(s.sshCfgPath, []byte(existing), 0600); err != nil {
		t.Fatal(err)
	}
	s.Hosts = []HostEntry{
		{Env: "dev", Name: "bastion", HostName: "1.2.3.4", User: "admin", Port: "22"},
	}
	if err := s.WriteSSHConfig(); err != nil {
		t.Fatalf("WriteSSHConfig: %v", err)
	}
	content := readFile(t, s.sshCfgPath)
	if !strings.Contains(content, "# my personal config") {
		t.Error("external content should be preserved")
	}
	if !strings.Contains(content, "Host dev-bastion") {
		t.Error("managed block should be written")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// SSHAlias
// ─────────────────────────────────────────────────────────────────────────────

func TestSSHAlias(t *testing.T) {
	cases := []struct {
		env, name string
		want      string
	}{
		{"stage", "config", "stage-config"},
		{"dev", "bastion", "dev-bastion"},
		{"", "bastion", "bastion"},
	}
	for _, c := range cases {
		if got := SSHAlias(c.env, c.name); got != c.want {
			t.Errorf("SSHAlias(%q, %q) = %q, want %q", c.env, c.name, got, c.want)
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// helpers
// ─────────────────────────────────────────────────────────────────────────────

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("readFile %s: %v", path, err)
	}
	return string(data)
}
