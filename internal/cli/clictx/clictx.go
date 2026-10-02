// @author Seok Kyun. Choi.
// @since 2026-09-07

// Package clictx holds the shared runtime state (config store, tunnel
// manager) that every CLI subcommand and the TUI entry point need.
package clictx

import (
	"os"

	"github.com/hive-ao/go-sshman/internal/config"
	"github.com/hive-ao/go-sshman/internal/tunnel"
)

// Context bundles the persistent store and the in-process tunnel manager.
type Context struct {
	Store *config.Store
	Mgr   *tunnel.Manager
}

// Load reads the config store (honoring SSHMAN_CONFIG / SSHMAN_SSH_CONFIG)
// and creates a fresh tunnel manager. It does not touch any SSH sockets —
// callers that need stale-socket cleanup (the TUI entry point) do that
// themselves, since running it on every CLI invocation would tear down
// tunnels the user still has running.
func (c *Context) Load() error {
	storePath := os.Getenv("SSHMAN_CONFIG")
	sshCfgPath := os.Getenv("SSHMAN_SSH_CONFIG")

	store, err := config.LoadStore(storePath, sshCfgPath)
	if err != nil {
		return err
	}
	c.Store = store
	c.Mgr = tunnel.NewManager()
	return nil
}
