# CHANGELOG

## 2026-11-05

에이전트·스크립트용 `--agent`(`--json`) 추가(sshman-mcp 기반) — hive CLI 공통 JSON 봉투, 질문·터미널 대기 없음. TUI·`host connect`·대화형 터널의 `tunnel start`·`--ask-password`는 늘 거부, `tunnel/host add·edit·rm`·`config export-ssh`는 공용 허용 목록(`~/.config/hive-cli/allow.yaml`의 `sshman:`)에 있을 때만(터널 항목이 실행 명령을 담아 항목 쓰기가 임의 실행이라서). 사람이 쓰는 기존 동작은 그대로.

## 2026-09-07

CLI 직접 명령(비-TUI) 지원 추가 — `sshman tunnel {list,start,stop,add,edit,rm,open}`, `sshman host {list,connect,add,edit,rm}`, `sshman config export-ssh`로 TUI의 모든 조작을 셸에서 직접 호출 가능. 인자 없는 `sshman`은 그대로 TUI 실행(`sshman tui`와 동일). `--output human|json` 지원.
비밀번호 자동 입력·브라우저 열기·비밀번호 키 이전 로직을 `internal/ui`에서 `internal/sshrun`·`internal/browser`·`keychain.SaveWithMigration`으로 분리해 TUI/CLI 공용화.

## 2026-08-14

SSH 비밀번호 자동 입력(sshpass 연동) 추가 — 호스트/터널에 저장한 비밀번호를 접속 시 자동 입력, OS
키체인에만 저장. macOS·Linux 지원, Windows는 별도 작업으로 보류. `build.sh`에 sshpass 자동 설치 단계 추가.

## 2026-08-13

TUI 사용성 개선 — 터널 에러 사유 노출, 전체중지(`ctrl+k`) 확인, 폼 반응형 너비, 전체 키맵 도움말(`?`), 필터 매칭 개수 표시. 오버레이 중 상태 갱신이 멈추던 버그, 필터 사용 후 `esc`로 앱이 조용히 종료되던 버그, 필터링 중 매칭 개수가 주기적으로 0으로 깜빡이던 버그도 함께 수정.
build.sh에 `go env GOOS` 기반 OS 감지 추가 — Linux/WSL에서 darwin 바이너리가 잘못 설치되는 문제 예방.
dist/ 바이너리 git 추적 제거 — `.gitignore`의 `#dist` 주석 해제, 커밋된 바이너리 2개와 우연히 들어간 `dist/config`·`dist/아카이브.zip` `git rm --cached`.

## 2026-08-03

build.sh를 go-cli 지침의 전역 설치형 표준 패턴으로 변경 — `~/.local/bin` 자동 설치, 코드사이닝 캐시 문제 예방.

## 2026-05-31

README에 SFTP 사용 시 호스트 키 충돌 원인·해결 가이드 추가.
Hosts 탭 SSH 접속 시 env prefix 누락으로 잘못된 베스천 경유 버그 수정.
interactive SSH 접속(배스천·Hosts 탭)에 ConnectTimeout=15 기본 적용. 개별 설정 시 우선.

## 2026-05-30

환경(env) 분류 필드 도입, `(env, name)` 중복 제한, SSH config 명시적 내보내기(`ctrl+e`), 복제 기능(`c`), config.json 마이그레이션(중복 19개 제거, 접두사 분리).
포트 재배정 정보 리스트 상시 표시, 브라우저 열기 재배정 포트 반영.
복제 터널 독립 실행·재시작 버그 수정 (Manager 키·소켓 경로를 env/name 기준으로 변경).
signal handler os.Exit 버그 수정 — 터미널 raw 모드 잔류 및 SSH orphan 프로세스 문제 해결.
SSH ConnectTimeout=15 추가 — bastion 연결 불가 시 무한 대기 방지.
