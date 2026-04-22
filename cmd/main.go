package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"sshman/internal/config"
	"sshman/internal/tunnel"
	"sshman/internal/ui"
	"sshman/internal/web"
)

func main() {
	storePath := os.Getenv("SSHMAN_CONFIG")
	sshCfgPath := os.Getenv("SSHMAN_SSH_CONFIG")

	store, err := config.LoadStore(storePath, sshCfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "설정 로드 실패: %v\n", err)
		log.Fatal(err)
	}

	mgr := tunnel.NewManager()

	webSrv, err := web.NewServer(store, mgr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "웹서버 포트 할당 실패: %v\n", err)
		log.Fatal(err)
	}
	go webSrv.Start()
	fmt.Printf("웹 UI: http://localhost:%d\n", webSrv.Port())

	m := ui.NewModelWithManager(store, mgr, webSrv.Port())

	p := tea.NewProgram(
		m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "오류: %v\n", err)
		log.Fatal(err)
	}
}
