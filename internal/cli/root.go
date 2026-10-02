// @author Seok Kyun. Choi.
// @since 2026-09-07

// Package cli wires the Cobra command tree: bare "sshman" (and "sshman
// tui") launch the TUI, while "sshman tunnel ..." / "sshman host ..." /
// "sshman config ..." run the same operations as direct, non-interactive
// commands. See docs/design.md "CLI ↔ TUI 관계" for why bare invocation
// stays TUI instead of printing help.
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/cli/configcmd"
	"github.com/hive-ao/go-sshman/internal/cli/hostcmd"
	"github.com/hive-ao/go-sshman/internal/cli/tunnelcmd"
)

// NewRootCmd builds the full command tree.
func NewRootCmd() *cobra.Command {
	ctx := &clictx.Context{}

	cmd := &cobra.Command{
		Use:           "sshman",
		Short:         "SSH 터널 관리 + SSH 접속 (TUI 또는 직접 명령)",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return ctx.Load()
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI(ctx)
		},
	}

	cmd.AddCommand(newTUICmd(ctx))
	cmd.AddCommand(tunnelcmd.NewCommand(ctx))
	cmd.AddCommand(hostcmd.NewCommand(ctx))
	cmd.AddCommand(configcmd.NewCommand(ctx))

	return cmd
}

// Execute runs the root command and returns the process exit code.
func Execute() int {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		return 1
	}
	return 0
}
