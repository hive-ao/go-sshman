// @author Seok Kyun. Choi.
// @since 2026-09-07

// Package configcmd implements the "sshman config ..." subcommand tree.
package configcmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/clictx"
)

// NewCommand builds the "config" command and its verb subcommands.
func NewCommand(ctx *clictx.Context) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "sshman 설정 관리",
	}
	cmd.AddCommand(newExportSSHCmd(ctx))
	return cmd
}

func newExportSSHCmd(ctx *clictx.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "export-ssh",
		Short: "~/.ssh/config를 현재 호스트 목록으로 다시 생성 (TUI ctrl+e와 동일)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := ctx.Store.WriteSSHConfig(); err != nil {
				return err
			}
			fmt.Println("SSH config 내보내기 완료")
			return nil
		},
	}
}
