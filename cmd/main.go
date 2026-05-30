// @author Seok Kyun. Choi.
// @since 2026-05-30
package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"sshman/internal/config"
	"sshman/internal/ui"
)

func main() {
	storePath := os.Getenv("SSHMAN_CONFIG")
	sshCfgPath := os.Getenv("SSHMAN_SSH_CONFIG")

	store, err := config.LoadStore(storePath, sshCfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "설정 로드 실패: %v\n", err)
		log.Fatal(err)
	}

	p := tea.NewProgram(
		ui.NewModel(store),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "오류: %v\n", err)
		log.Fatal(err)
	}
}
