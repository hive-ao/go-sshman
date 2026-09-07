// @author Seok Kyun. Choi.
// @since 2026-09-07

// Package tunnelcmd implements the "sshman tunnel ..." subcommand tree.
package tunnelcmd

import (
	"github.com/spf13/cobra"

	"sshman/internal/cli/clictx"
	"sshman/internal/config"
)

// NewCommand builds the "tunnel" command and its verb subcommands.
func NewCommand(ctx *clictx.Context) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tunnel",
		Short: "SSH 터널 관리",
	}
	cmd.AddCommand(newListCmd(ctx))
	cmd.AddCommand(newStartCmd(ctx))
	cmd.AddCommand(newStopCmd(ctx))
	cmd.AddCommand(newAddCmd(ctx))
	cmd.AddCommand(newEditCmd(ctx))
	cmd.AddCommand(newRmCmd(ctx))
	cmd.AddCommand(newOpenCmd(ctx))
	return cmd
}

// findTunnel returns a pointer into ctx.Store.Tunnels (so callers can mutate
// it before UpdateTunnel) and its index, or (nil, -1) when not found.
func findTunnel(store *config.Store, env, name string) (*config.TunnelEntry, int) {
	for i := range store.Tunnels {
		if store.Tunnels[i].Env == env && store.Tunnels[i].Name == name {
			return &store.Tunnels[i], i
		}
	}
	return nil, -1
}
