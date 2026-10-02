// @author Seok Kyun. Choi.
// @since 2026-09-07
package hostcmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/config"
	"github.com/hive-ao/go-sshman/internal/keychain"
)

func newRmCmd(ctx *clictx.Context) *cobra.Command {
	var env string
	cmd := &cobra.Command{
		Use:   "rm <name>",
		Short: "호스트 삭제",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			h, idx := findHost(ctx.Store, env, name)
			if idx < 0 {
				return fmt.Errorf("호스트를 찾을 수 없습니다: %s", config.EntryLabel(env, name))
			}
			if err := ctx.Store.DeleteHost(idx); err != nil {
				return err
			}
			_ = keychain.Delete(keychain.Key("host", h.Env, h.Name))
			fmt.Println("삭제됨:", config.EntryLabel(h.Env, h.Name))
			return nil
		},
	}
	cmd.Flags().StringVar(&env, "env", "", "환경")
	return cmd
}
