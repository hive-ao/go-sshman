// @author Seok Kyun. Choi.
// @since 2026-05-30
package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// SSHHost represents a parsed SSH config host entry
type SSHHost struct {
	Name         string
	HostName     string
	User         string
	Port         string
	ProxyJump    string
	IdentityFile string
}

// ParseSSHConfig parses ~/.ssh/config and returns a list of hosts
func ParseSSHConfig(path string) ([]SSHHost, error) {
	if path == "" {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, ".ssh", "config")
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var hosts []SSHHost
	var current *SSHHost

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
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		switch strings.ToLower(key) {
		case "host":
			if current != nil && current.Name != "*" {
				hosts = append(hosts, *current)
			}
			current = &SSHHost{Name: val, Port: "22"}
		case "hostname":
			if current != nil {
				current.HostName = val
			}
		case "user":
			if current != nil {
				current.User = val
			}
		case "port":
			if current != nil {
				current.Port = val
			}
		case "proxyjump":
			if current != nil {
				current.ProxyJump = val
			}
		case "identityfile":
			if current != nil {
				current.IdentityFile = val
			}
		}
	}

	if current != nil && current.Name != "*" {
		hosts = append(hosts, *current)
	}

	// Apply wildcard defaults
	return hosts, scanner.Err()
}

// GetDefaultSSHConfigPath returns the default SSH config file path
func GetDefaultSSHConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ssh", "config")
}
