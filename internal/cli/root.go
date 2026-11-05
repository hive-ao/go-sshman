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
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/agentmode"
	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/cli/configcmd"
	"github.com/hive-ao/go-sshman/internal/cli/hostcmd"
	"github.com/hive-ao/go-sshman/internal/cli/tunnelcmd"
)

// NewRootCmd builds the full command tree.
func NewRootCmd() *cobra.Command {
	ctx := &clictx.Context{}
	var agent, jsonOut bool

	cmd := &cobra.Command{
		Use:           "sshman",
		Short:         "SSH 터널 관리 + SSH 접속 (TUI 또는 직접 명령)",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if agent {
				agentmode.Enable()
				op := strings.TrimSpace(strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()))
				ask := false
				if f := cmd.Flags().Lookup("ask-password"); f != nil {
					ask = f.Value.String() == "true"
				}
				if err := agentmode.Policy(op, ask); err != nil {
					return err
				}
			}
			if agent || jsonOut {
				// list 명령은 JSON으로 낸다(agentmode.Run이 봉투로 감싼다).
				if f := cmd.Flags().Lookup("output"); f != nil {
					_ = f.Value.Set("json")
				}
			}
			return ctx.Load()
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI(ctx)
		},
	}

	cmd.PersistentFlags().BoolVar(&agent, "agent", false, "에이전트 모드: JSON 봉투({status,data,meta})로 출력, 터미널이 필요한 명령·ssh 설정을 바꾸는 명령은 거부")
	cmd.PersistentFlags().BoolVar(&jsonOut, "json", false, "list 명령을 JSON으로 출력 (--output json과 같음)")
	cmd.AddCommand(newTUICmd(ctx))
	cmd.AddCommand(tunnelcmd.NewCommand(ctx))
	cmd.AddCommand(hostcmd.NewCommand(ctx))
	cmd.AddCommand(configcmd.NewCommand(ctx))

	return cmd
}

// Execute runs the root command and returns the process exit code.
func Execute() int { return execute(os.Args[1:]) }

func execute(args []string) int {
	runRoot := func() error {
		cmd := NewRootCmd()
		cmd.SetArgs(args)
		return cmd.Execute()
	}
	if agentmode.Requested(args) {
		return agentmode.Run(runRoot)
	}
	if err := runRoot(); err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		return 1
	}
	return 0
}
