// @author Seok Kyun. Choi.
// @since 2026-09-07
package hostcmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/cli/cliutil"
	"github.com/hive-ao/go-sshman/internal/config"
	"github.com/hive-ao/go-sshman/internal/keychain"
	"github.com/hive-ao/go-sshman/internal/sshrun"
)

func newConnectCmd(ctx *clictx.Context) *cobra.Command {
	var env string
	cmd := &cobra.Command{
		Use:   "connect <name>",
		Short: "SSH 접속",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			h, idx := findHost(ctx.Store, env, name)
			if idx < 0 {
				return fmt.Errorf("호스트를 찾을 수 없습니다: %s", config.EntryLabel(env, name))
			}
			pwKey := keychain.Key("host", h.Env, h.Name)
			sshArgs := sshrun.WithDefaultSSHOption([]string{config.SSHAlias(h.Env, h.Name)}, "ConnectTimeout=15")
			warning, err := cliutil.RunForeground("ssh", sshArgs, pwKey)
			if warning != "" {
				fmt.Println("경고:", warning)
			}
			if err != nil {
				return fmt.Errorf("접속 종료: %w", err)
			}
			fmt.Println("접속 종료")
			return nil
		},
	}
	cmd.Flags().StringVar(&env, "env", "", "환경")
	return cmd
}
