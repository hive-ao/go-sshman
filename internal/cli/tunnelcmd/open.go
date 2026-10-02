// @author Seok Kyun. Choi.
// @since 2026-09-07
package tunnelcmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/browser"
	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/config"
	"github.com/hive-ao/go-sshman/internal/tunnel"
)

func newOpenCmd(ctx *clictx.Context) *cobra.Command {
	var env string
	cmd := &cobra.Command{
		Use:   "open <name>",
		Short: "실행 중인 포트 포워딩 터널을 브라우저로 열기",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			t, idx := findTunnel(ctx.Store, env, name)
			if idx < 0 {
				return fmt.Errorf("터널을 찾을 수 없습니다: %s", config.EntryLabel(env, name))
			}
			port := tunnel.ExtractLocalPort(t.Args)
			if port == "" {
				return fmt.Errorf("포트 포워딩 터널이 아닙니다: %s", name)
			}
			entry := tunnel.Entry{Env: t.Env, Name: t.Name, Command: t.Command, Args: t.Args}
			proc := ctx.Mgr.GetOrCreate(entry)
			if !tunnel.SocketAlive(proc.SocketPath()) {
				return fmt.Errorf("터널을 먼저 시작하세요: %s", config.EntryLabel(t.Env, t.Name))
			}
			url := "http://localhost:" + port
			if err := browser.Open(url); err != nil {
				return err
			}
			fmt.Println("브라우저 열기:", url)
			return nil
		},
	}
	cmd.Flags().StringVar(&env, "env", "", "환경")
	return cmd
}
