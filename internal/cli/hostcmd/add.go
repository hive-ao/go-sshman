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

func newAddCmd(ctx *clictx.Context) *cobra.Command {
	var env, hostname, user, port, proxyJump, identityFile string
	var askPassword bool
	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "호스트 추가",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if hostname == "" {
				return fmt.Errorf("--hostname은 필수입니다")
			}
			h := config.HostEntry{
				Env: env, Name: name, HostName: hostname, User: user, Port: port,
				ProxyJump: proxyJump, IdentityFile: identityFile,
			}
			if err := ctx.Store.AddHost(h); err != nil {
				return err
			}
			if askPassword {
				pw, err := cliutil.PromptPassword("비밀번호: ")
				if err != nil {
					return err
				}
				if pw != "" {
					if warning := keychain.SaveWithMigration("host", "", "", env, name, pw); warning != "" {
						fmt.Println("경고:", warning)
					}
				}
			}
			fmt.Println("추가됨:", config.EntryLabel(env, name))
			return nil
		},
	}
	cmd.Flags().StringVar(&env, "env", "", "환경")
	cmd.Flags().StringVar(&hostname, "hostname", "", "접속 대상 호스트 (필수)")
	cmd.Flags().StringVar(&user, "user", "", "SSH 사용자")
	cmd.Flags().StringVar(&port, "port", "", "SSH 포트 (기본 22)")
	cmd.Flags().StringVar(&proxyJump, "proxy-jump", "", "ProxyJump alias (예: dev-bastion)")
	cmd.Flags().StringVar(&identityFile, "identity-file", "", "SSH 개인 키 경로")
	cmd.Flags().BoolVar(&askPassword, "ask-password", false, "비밀번호를 입력받아 키체인에 저장")
	return cmd
}
