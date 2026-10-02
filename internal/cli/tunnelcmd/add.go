// @author Seok Kyun. Choi.
// @since 2026-09-07
package tunnelcmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/cli/cliutil"
	"github.com/hive-ao/go-sshman/internal/config"
	"github.com/hive-ao/go-sshman/internal/keychain"
)

func newAddCmd(ctx *clictx.Context) *cobra.Command {
	var env, command string
	var askPassword bool
	cmd := &cobra.Command{
		Use:   "add <name> -- <ssh-args...>",
		Short: "터널 추가",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			sshArgs := args[1:]
			if len(sshArgs) == 0 {
				return fmt.Errorf("SSH 인자가 필요합니다: -- 뒤에 지정하세요 (예: -- -N -L 18200:10.0.0.1:18200 -p 40022 user@host)")
			}
			t := config.TunnelEntry{Env: env, Name: name, Command: command, Args: sshArgs}
			if err := ctx.Store.AddTunnel(t); err != nil {
				return err
			}
			if askPassword {
				pw, err := cliutil.PromptPassword("비밀번호: ")
				if err != nil {
					return err
				}
				if pw != "" {
					if warning := keychain.SaveWithMigration("tunnel", "", "", env, name, pw); warning != "" {
						fmt.Println("경고:", warning)
					}
				}
			}
			fmt.Println("추가됨:", config.EntryLabel(env, name))
			return nil
		},
	}
	cmd.Flags().StringVar(&env, "env", "", "환경")
	cmd.Flags().StringVar(&command, "command", "ssh", "실행할 명령")
	cmd.Flags().BoolVar(&askPassword, "ask-password", false, "비밀번호를 입력받아 키체인에 저장")
	return cmd
}
