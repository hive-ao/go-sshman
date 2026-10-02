// @author Seok Kyun. Choi.
// @since 2026-09-07
package hostcmd

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-sshman/internal/cli/clictx"
	"github.com/hive-ao/go-sshman/internal/config"
	"github.com/hive-ao/go-sshman/internal/output"
)

// hostRow is one row of "host list" output (human table or JSON).
type hostRow struct {
	Env          string `json:"env"`
	Name         string `json:"name"`
	Alias        string `json:"alias"`
	HostName     string `json:"hostname"`
	User         string `json:"user"`
	Port         string `json:"port"`
	ProxyJump    string `json:"proxy_jump,omitempty"`
	IdentityFile string `json:"identity_file,omitempty"`
}

type hostTable []hostRow

func (t hostTable) Header() []string {
	return []string{"ENV", "NAME", "ALIAS", "HOSTNAME", "USER", "PORT", "PROXYJUMP"}
}

func (t hostTable) Rows() [][]string {
	rows := make([][]string, len(t))
	for i, r := range t {
		rows[i] = []string{r.Env, r.Name, r.Alias, r.HostName, r.User, r.Port, r.ProxyJump}
	}
	return rows
}

func newListCmd(ctx *clictx.Context) *cobra.Command {
	var env, format string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "호스트 목록 조회",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			f, err := output.ParseFormat(format)
			if err != nil {
				return err
			}
			rows := hostTable{}
			for _, h := range ctx.Store.Hosts {
				if env != "" && h.Env != env {
					continue
				}
				rows = append(rows, hostRow{
					Env: h.Env, Name: h.Name, Alias: config.SSHAlias(h.Env, h.Name),
					HostName: h.HostName, User: h.User, Port: h.Port,
					ProxyJump: h.ProxyJump, IdentityFile: h.IdentityFile,
				})
			}
			return output.Write(cmd.OutOrStdout(), f, rows)
		},
	}
	cmd.Flags().StringVar(&env, "env", "", "환경 필터")
	cmd.Flags().StringVarP(&format, "output", "o", "human", "출력 포맷 (human|json)")
	return cmd
}
