// @author Seok Kyun. Choi.
// @since 2026-09-07
package tunnelcmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/agentmode"
	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/cli/cliutil"
	"github.com/hive-ao/go-sshman/internal/config"
	"github.com/hive-ao/go-sshman/internal/keychain"
	"github.com/hive-ao/go-sshman/internal/sshrun"
	"github.com/hive-ao/go-sshman/internal/tunnel"
)

func newStartCmd(ctx *clictx.Context) *cobra.Command {
	var env string
	cmd := &cobra.Command{
		Use:   "start <name>",
		Short: "터널 시작 (대화형 터널은 즉시 접속)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			t, idx := findTunnel(ctx.Store, env, name)
			if idx < 0 {
				return fmt.Errorf("터널을 찾을 수 없습니다: %s", config.EntryLabel(env, name))
			}
			entry := tunnel.Entry{Env: t.Env, Name: t.Name, Command: t.Command, Args: t.Args}
			pwKey := keychain.Key("tunnel", t.Env, t.Name)

			if entry.IsInteractive() {
				if agentmode.Enabled() {
					return agentmode.Refused("대화형 터널은 터미널이 필요한 SSH 세션을 엽니다", "sshman tunnel start "+name)
				}
				sshArgs := sshrun.WithDefaultSSHOption(entry.Args, "ConnectTimeout=15")
				warning, err := cliutil.RunForeground(entry.Command, sshArgs, pwKey)
				printWarning(warning)
				if err != nil {
					return fmt.Errorf("접속 종료: %w", err)
				}
				fmt.Println("접속 종료")
				return nil
			}

			proc := ctx.Mgr.GetOrCreate(entry)
			if tunnel.SocketAlive(proc.SocketPath()) {
				fmt.Println("이미 실행 중입니다:", config.EntryLabel(t.Env, t.Name))
				return nil
			}

			patchedArgs, remapped := tunnel.PatchPortConflicts(entry.Args)
			originalArgs := proc.Entry.Args
			proc.Entry.Args = patchedArgs
			cmdName, fgArgs := proc.BuildForegroundArgs()
			proc.Entry.Args = originalArgs

			warning, runErr := cliutil.RunForeground(cmdName, fgArgs, pwKey)
			if !tunnel.SocketAlive(proc.SocketPath()) {
				if runErr != nil {
					return fmt.Errorf("터널 시작 실패: %w", runErr)
				}
				return fmt.Errorf("터널 연결 실패: %s", config.EntryLabel(t.Env, t.Name))
			}

			msg := "터널 시작됨: " + config.EntryLabel(t.Env, t.Name)
			if len(remapped) > 0 {
				var parts []string
				for old, newp := range remapped {
					parts = append(parts, old+"→"+newp)
				}
				msg += " (포트 재배정: " + strings.Join(parts, ", ") + ")"
			}
			fmt.Println(msg)
			printWarning(warning)
			return nil
		},
	}
	cmd.Flags().StringVar(&env, "env", "", "환경")
	return cmd
}

func printWarning(warning string) {
	if warning != "" {
		fmt.Println("경고:", warning)
	}
}
