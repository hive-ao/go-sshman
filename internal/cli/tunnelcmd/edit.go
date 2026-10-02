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

func newEditCmd(ctx *clictx.Context) *cobra.Command {
	var env, newEnv, newName, command string
	var askPassword bool
	cmd := &cobra.Command{
		Use:   "edit <name> [-- <ssh-args...>]",
		Short: "터널 수정 (지정하지 않은 필드는 유지)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			sshArgs := args[1:]
			t, idx := findTunnel(ctx.Store, env, name)
			if idx < 0 {
				return fmt.Errorf("터널을 찾을 수 없습니다: %s", config.EntryLabel(env, name))
			}
			updated := *t
			if cmd.Flags().Changed("new-env") {
				updated.Env = newEnv
			}
			if cmd.Flags().Changed("new-name") {
				updated.Name = newName
			}
			if cmd.Flags().Changed("command") {
				updated.Command = command
			}
			if len(sshArgs) > 0 {
				updated.Args = sshArgs
			}
			if err := ctx.Store.UpdateTunnel(idx, updated); err != nil {
				return err
			}

			pw := ""
			if askPassword {
				var err error
				pw, err = cliutil.PromptPassword("비밀번호: ")
				if err != nil {
					return err
				}
			}
			if askPassword || updated.Env != t.Env || updated.Name != t.Name {
				if warning := keychain.SaveWithMigration("tunnel", t.Env, t.Name, updated.Env, updated.Name, pw); warning != "" {
					fmt.Println("경고:", warning)
				}
			}
			fmt.Println("수정됨:", config.EntryLabel(updated.Env, updated.Name))
			return nil
		},
	}
	cmd.Flags().StringVar(&env, "env", "", "환경 (대상 검색)")
	cmd.Flags().StringVar(&newEnv, "new-env", "", "새 환경")
	cmd.Flags().StringVar(&newName, "new-name", "", "새 이름")
	cmd.Flags().StringVar(&command, "command", "", "실행할 명령")
	cmd.Flags().BoolVar(&askPassword, "ask-password", false, "비밀번호를 새로 입력받아 갱신")
	return cmd
}
