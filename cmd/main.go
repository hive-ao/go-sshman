// @author Seok Kyun. Choi.
// @since 2026-05-30
package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"sshman/internal/config"
	"sshman/internal/tunnel"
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

	// 이전 세션의 잔여 소켓 정리 (비정상 종료 대비)
	tunnel.CleanupAllSockets()

	mgr := tunnel.NewManager()

	p := tea.NewProgram(
		ui.NewModel(store, mgr),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "오류: %v\n", err)
		log.Fatal(err)
	}

	// q 키, ctrl+c 어느 경로든 bubbletea 정상 종료 후 터널 전체 중지
	mgr.StopAll()
}
