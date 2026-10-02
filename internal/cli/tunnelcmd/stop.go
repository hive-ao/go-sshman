// @author Seok Kyun. Choi.
// @since 2026-09-07
package tunnelcmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/config"
	"github.com/hive-ao/go-sshman/internal/tunnel"
)

func newStopCmd(ctx *clictx.Context) *cobra.Command {
	var env string
	var all bool
	cmd := &cobra.Command{
		Use:   "stop [name]",
		Short: "터널 중지",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if all {
				for _, t := range ctx.Store.Tunnels {
					entry := tunnel.Entry{Env: t.Env, Name: t.Name, Command: t.Command, Args: t.Args}
					_ = ctx.Mgr.GetOrCreate(entry).Stop()
				}
				fmt.Println("모든 터널 중지됨")
				return nil
			}
			if len(args) != 1 {
				return fmt.Errorf("터널 이름을 지정하거나 --all을 사용하세요")
			}
			name := args[0]
			t, idx := findTunnel(ctx.Store, env, name)
			if idx < 0 {
				return fmt.Errorf("터널을 찾을 수 없습니다: %s", config.EntryLabel(env, name))
			}
			entry := tunnel.Entry{Env: t.Env, Name: t.Name, Command: t.Command, Args: t.Args}
			_ = ctx.Mgr.GetOrCreate(entry).Stop()
			fmt.Println("중지됨:", config.EntryLabel(t.Env, t.Name))
			return nil
		},
	}
	cmd.Flags().StringVar(&env, "env", "", "환경")
	cmd.Flags().BoolVar(&all, "all", false, "모든 터널 중지")
	return cmd
}
