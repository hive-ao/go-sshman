// @author Seok Kyun. Choi.
// @since 2026-09-07

// Package hostcmd implements the "sshman host ..." subcommand tree.
package hostcmd

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/config"
)

// NewCommand builds the "host" command and its verb subcommands.
func NewCommand(ctx *clictx.Context) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "host",
		Short: "SSH 호스트 관리 (~/.ssh/config)",
	}
	cmd.AddCommand(newListCmd(ctx))
	cmd.AddCommand(newConnectCmd(ctx))
	cmd.AddCommand(newAddCmd(ctx))
	cmd.AddCommand(newEditCmd(ctx))
	cmd.AddCommand(newRmCmd(ctx))
	return cmd
}

// findHost returns a pointer into ctx.Store.Hosts (so callers can mutate it
// before UpdateHost) and its index, or (nil, -1) when not found.
func findHost(store *config.Store, env, name string) (*config.HostEntry, int) {
	for i := range store.Hosts {
		if store.Hosts[i].Env == env && store.Hosts[i].Name == name {
			return &store.Hosts[i], i
		}
	}
	return nil, -1
}
