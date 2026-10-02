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
)

func newEditCmd(ctx *clictx.Context) *cobra.Command {
	var env, newEnv, newName, hostname, user, port, proxyJump, identityFile string
	var askPassword bool
	cmd := &cobra.Command{
		Use:   "edit <name>",
		Short: "호스트 수정 (지정하지 않은 필드는 유지)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			h, idx := findHost(ctx.Store, env, name)
			if idx < 0 {
				return fmt.Errorf("호스트를 찾을 수 없습니다: %s", config.EntryLabel(env, name))
			}
			updated := *h
			if cmd.Flags().Changed("new-env") {
				updated.Env = newEnv
			}
			if cmd.Flags().Changed("new-name") {
				updated.Name = newName
			}
			if cmd.Flags().Changed("hostname") {
				updated.HostName = hostname
			}
			if cmd.Flags().Changed("user") {
				updated.User = user
			}
			if cmd.Flags().Changed("port") {
				updated.Port = port
			}
			if cmd.Flags().Changed("proxy-jump") {
				updated.ProxyJump = proxyJump
			}
			if cmd.Flags().Changed("identity-file") {
				updated.IdentityFile = identityFile
			}
			if err := ctx.Store.UpdateHost(idx, updated); err != nil {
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
			if askPassword || updated.Env != h.Env || updated.Name != h.Name {
				if warning := keychain.SaveWithMigration("host", h.Env, h.Name, updated.Env, updated.Name, pw); warning != "" {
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
	cmd.Flags().StringVar(&hostname, "hostname", "", "접속 대상 호스트")
	cmd.Flags().StringVar(&user, "user", "", "SSH 사용자")
	cmd.Flags().StringVar(&port, "port", "", "SSH 포트")
	cmd.Flags().StringVar(&proxyJump, "proxy-jump", "", "ProxyJump alias")
	cmd.Flags().StringVar(&identityFile, "identity-file", "", "SSH 개인 키 경로")
	cmd.Flags().BoolVar(&askPassword, "ask-password", false, "비밀번호를 새로 입력받아 갱신")
	return cmd
}
