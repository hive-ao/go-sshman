# SSH 비밀번호 자동 입력 (sshpass 연동) — 2026-08-14

## 목표

SSH 접속/터널 최초 연결 시 사용자가 매번 손으로 입력하는 비밀번호를 자동화한다. SSH 비대칭 키 설정은
쓰지 않는다는 전제 하에, `sshpass`로 기존 `ssh` 실행 구조를 감싸고 비밀번호는 OS 키체인에 저장한다.

## 범위 결정

- **macOS + Linux 지원, Windows는 이번 작업에서 제외.** `sshpass`가 Windows용 표준 도구가 아니라
  (`plink.exe` 등 완전히 다른 명령 체계 필요) Windows 지원은 별도 작업으로 미룬다. `docs/design.md`
  "제약 및 설계 결정"에 이 결정을 기록한다.
- sshpass 래핑 로직(Go 코드)은 OS 분기가 없는 순수 `exec.Command` 조작이라 macOS/Linux에서 동일하게
  동작한다. 추가 작업이 필요한 부분은 `build.sh`의 sshpass 자동 설치 단계뿐이며, macOS(brew)와
  Linux(apt/dnf/pacman) 분기를 함께 넣는다. `build.bat`(Windows)은 건드리지 않는다.
- 비밀번호 저장은 OS 키체인(macOS Keychain / Linux Secret Service)만 쓴다. `config.json`에는 평문은
  물론 비밀번호 존재 여부 플래그도 넣지 않는다 — Host/Tunnel 이름은 이미 env+name으로 유일하므로
  그 자체를 키체인 조회 키로 쓴다 (스키마 변경 없음).
- Clone(`c`)은 비밀번호를 복사하지 않는다 — 동일 비밀번호가 여러 항목에 암묵적으로 퍼지는 것을 방지.
- 비밀번호를 명시적으로 "지우는" UI는 만들지 않는다 — 항목 삭제 시 키체인 항목도 함께 삭제되므로,
  지우려면 삭제 후 재생성한다. (MVP 범위 — 필요해지면 별도 작업으로 확장)

---

## 범위(대상)

| 추가/변경 | 위치 | 용도 |
|---|---|---|
| `internal/keychain` (신규) | `Key/Set/Get/Delete` | OS 키체인 read/write 래퍼 |
| `internal/sshpass` (신규) | `Available/Wrap` | sshpass 유무 확인 + 커맨드 래핑 |
| `execSSH` (변경) | `internal/ui/model.go` | 접속 전 키체인 조회 → sshpass 래핑 |
| `startTunnel` (변경) | `internal/ui/model.go` | 터널 최초 연결에도 동일 적용 |
| `updateOverlay` (변경) | `internal/ui/model.go` | 저장/리네임 시 keychain.Set·이전, 삭제 시 keychain.Delete |
| `HostForm`/`TunnelForm` (변경) | `internal/ui/form.go` | 비밀번호 입력 필드(마스킹) 추가 |
| `build.sh` (변경) | 루트 | sshpass 자동 설치 시도 + 실패 시 안내 |

---

## 작업 항목

### 1. 의존성
- [ ] `github.com/zalando/go-keyring` 추가 (`go get` + `go mod tidy`)

### 2. `internal/keychain`
- [ ] `Key(kind, env, name string) string` — `"host:dev:bastion"` 형식
- [ ] `Set/Get/Delete` — `Get`은 `keyring.ErrNotFound`를 `ok=false, err=nil`로 변환

### 3. `internal/sshpass`
- [ ] `Available() bool` — `exec.LookPath("sshpass")`
- [ ] `Wrap(cmdName string, args []string, password string) (string, []string, []string)` —
      `sshpass -e <cmd> <args...>` + `SSHPASS=<password>` env (비밀번호를 `-p`로 넘기지 않음 — `ps` 노출 방지)

### 4. `internal/ui/form.go`
- [ ] `hfPassword`/`tfPassword` 필드 추가, `EchoMode = textinput.EchoPassword`
- [ ] Edit 모드는 기존 값을 채우지 않고 `keychain.Get` 존재 여부만으로 placeholder 전환
- [ ] `PasswordValue() string` 메서드 추가 (Value()와 분리 — HostEntry/TunnelEntry에는 비밀번호 안 넣음)

### 5. `internal/ui/model.go`
- [ ] `execSSH`에 `pwKey` 파라미터 추가, 호출부 2곳(host/interactive tunnel) 수정
- [ ] `startTunnel`에 동일 로직 적용
- [ ] sshpass 미설치 시 상태 메시지로 경고 후 기존 방식 폴백 (연결 차단 안 함)
- [ ] 저장 시 비밀번호 필드 비어있지 않으면 `keychain.Set`, 리네임 시 옛 키→새 키 이전
- [ ] 삭제 시 `keychain.Delete`

### 6. `build.sh`
- [ ] 앱 설치 후 sshpass 확인 단계 추가, macOS(brew)/Linux(apt/dnf/pacman) 분기
- [ ] 자동 설치 실패해도 빌드는 exit 0 유지, 수동 설치 안내 문구 출력

### 7. 문서
- [ ] `docs/design.md` 제약 및 설계 결정에 반영
- [ ] `README.md` 사용법 절 추가
- [ ] `CHANGELOG.md` + `changelog/20260814.md`
- [ ] `docs/tasks/README.md` 체크

---

## 진행 상태

계획 수립 및 사용자 승인 완료. 구현 착수.
