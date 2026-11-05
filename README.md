# sshman

SSH 터널 관리 + SSH 접속을 위한 TUI 도구 (Go + bubbletea)  
macOS · Windows 지원

## 기능

- **터널 관리** — `-N` 포트 포워딩 터널을 Space 한 번으로 시작/중지
- **브라우저 열기** — 터널이 실행 중일 때 `o` 키로 `http://localhost:포트` 를 기본 브라우저에서 바로 오픈
- **포트 충돌 자동 해결** — 이미 사용 중인 포트는 자동으로 랜덤 포트로 재배정
- **SSH 접속** — Hosts 탭에서 `~/.ssh/config` 호스트로 바로 접속
- **비밀번호 자동 입력** — 호스트/터널에 비밀번호를 저장해두면 접속 시 `sshpass`로 자동 입력 (macOS·Linux)
- **필터링** — `/` 키로 터널·호스트 즉시 검색

## 빌드 및 설치

### macOS (소스 빌드 후 설치)

```bash
./build.sh
```

`dist/`에 arm64·amd64 바이너리를 모두 빌드한 뒤, 현재 아키텍처에 맞는 바이너리를 `~/.local/bin/sshman`으로 자동 설치합니다.

> `~/.local/bin`이 `PATH`에 없다면 셸 설정(`~/.zshrc` 등)에 추가하세요:
> ```bash
> export PATH="$HOME/.local/bin:$PATH"
> ```

> **Gatekeeper 경고 시** (처음 실행할 때 "개발자를 확인할 수 없음" 메시지):
> ```bash
> xattr -dr com.apple.quarantine ~/.local/bin/sshman
> ```

### Windows (소스 빌드 후 설치)

PowerShell 또는 명령 프롬프트에서 실행:

```powershell
# 1. 빌드 (dist\ 에 바이너리 생성)
.\build.bat

# 2. 설치 — PATH가 잡힌 폴더에 복사
copy dist\sshman-windows-amd64.exe C:\Windows\System32\sshman.exe
```

> `C:\Windows\System32` 대신 `%USERPROFILE%\bin` 등 사용자 PATH 폴더를 사용해도 됩니다.

## 실행

```bash
sshman        # TUI 실행
```

`sshman`은 TUI 외에 셸에서 바로 호출하는 **직접 명령(CLI)** 도 지원한다. 아래 "CLI 직접 명령" 참고.

## 화면 구성

```
  SSH Manager
  Tunnels  |  Hosts

  2/11 running  space/enter=접속·토글  a=추가  e=수정  d=삭제  /=필터
  ● DEV_bastion
    ssh -p 40022 admin@192.0.2.10   [enter=접속]
  ● DEV_vault                              ⏱ 12m5s
    ssh -o StrictHostKeyChecking=no -L 18200:10.0.0.1:18200 ...  [space=중지  o=브라우저]
  ○ STG_vault
    ssh -o StrictHostKeyChecking=no -L 18200:10.0.0.2:18200 ...  [space=토글]

  tab:탭전환  q:종료  ctrl+k:전체중지  o:브라우저열기
```

### Tunnels 탭 (기본)

| 키 | 동작 |
|----|------|
| `space` | 포트 포워딩 터널 시작/중지 |
| `enter` | bastion 터널 SSH 터미널 직접 접속 |
| `o` | 실행 중인 터널의 `http://localhost:포트` 를 기본 브라우저로 열기 |
| `a` | 새 터널 추가 |
| `e` | 선택된 터널 수정 |
| `d` | 선택된 터널 삭제 |
| `/` | 터널 이름 필터링 |
| `ctrl+k` | 모든 터널 한 번에 중지 (실행 중인 터널이 있으면 확인) |
| `?` | 전체 키맵 도움말 |
| `tab` | Hosts 탭으로 전환 |
| `q` / `ctrl+c` | 종료 (실행 중인 터널 전부 종료) |

### Hosts 탭

`~/.ssh/config`를 자동 파싱하여 Host 목록을 표시합니다.

| 키 | 동작 |
|----|------|
| `enter` | 선택된 Host로 SSH 접속 |
| `a` | 새 호스트 추가 |
| `e` | 선택된 호스트 수정 |
| `d` | 선택된 호스트 삭제 |
| `/` | 호스트 이름 필터링 |
| `tab` | Tunnels 탭으로 전환 |

## CLI 직접 명령

TUI의 모든 조작(터널 시작/중지/추가/수정/삭제/브라우저 열기, 호스트 접속/추가/수정/삭제)을 셸에서 직접 호출할 수 있다. 이름/환경으로 대상을 지정하는 `--env` 플래그를 공통으로 쓴다 (미지정 시 env 없는 항목).

```bash
sshman tunnel list [--env dev] [-o human|json]   # 터널 목록 (실행 여부는 소켓 생존으로 판단)
sshman tunnel start <name> [--env dev]           # 시작 (대화형 터널은 즉시 접속)
sshman tunnel stop <name> [--env dev]            # 중지
sshman tunnel stop --all                         # 전체 중지
sshman tunnel add <name> --env dev -- <ssh-args...>          # 추가 (SSH 인자는 -- 뒤에)
sshman tunnel edit <name> --env dev [--new-name x] [-- <ssh-args...>]  # 수정 (미지정 필드 유지)
sshman tunnel rm <name> [--env dev]              # 삭제
sshman tunnel open <name> [--env dev]            # 실행 중인 포트 포워딩 터널을 브라우저로 열기

sshman host list [--env dev] [-o human|json]     # 호스트 목록
sshman host connect <name> [--env dev]           # SSH 접속
sshman host add <name> --env dev --hostname <ip> [--user u] [--port p] [--proxy-jump alias] [--identity-file path]
sshman host edit <name> --env dev [--new-name x] [--hostname ip] ...   # 수정 (미지정 필드 유지)
sshman host rm <name> [--env dev]                # 삭제

sshman config export-ssh                         # ~/.ssh/config 재생성 (TUI ctrl+e와 동일)
```

- 비밀번호는 `--ask-password`를 붙이면 에코 없이 입력받아 OS 키체인에 저장한다 (평문 플래그 인자로는 받지 않는다).
- **CLI는 명령마다 새 프로세스로 뜬다** — TUI처럼 실행 상태를 메모리에 유지하지 않고, SSH 소켓 파일의 생존 여부로만 판단한다. `tunnel open`은 시작 시 포트 충돌이 없었던 터널만 정확히 연다 (자세한 제약은 `docs/design.md` "CLI 실행 모델" 참고).

### 에이전트·스크립트용 (`--agent`)

`--agent`(또는 `--json`)를 붙이면 hive CLI 공통 JSON 봉투로 낸다. MCP 서버(`sshman-mcp`)가 이 모드로 부른다.

```bash
sshman --agent tunnel list                # {"status":"success","data":[…],"meta":{"total":N}}
sshman --agent tunnel start dev-vault     # 포트 포워딩(-N) 터널만
```

실패는 `{"status":"error","error":{"code","message","human_command"}}`이고 종료 코드는 `usage`·`not_found` 2, `failed` 1, `refused`·`not_allowed` 4다. `--agent`는 질문하지 않고 터미널을 기다리지 않는다.

- **늘 거부(`refused`)**: TUI, `host connect`, 대화형 터널의 `tunnel start`, `--ask-password` — 터미널이 필요하다. 응답의 `human_command`를 사람이 직접 실행한다.
- **기본으로 막힘(`not_allowed`)**: `tunnel add`·`tunnel edit`·`tunnel rm`·`host add`·`host edit`·`host rm`·`config export-ssh`. 터널 항목은 실행할 명령을 담고 있어(`--command`) 이후 `tunnel start`가 그것을 실행하므로, 에이전트가 항목을 쓰는 것은 임의 명령 실행이다. `rm`은 저장된 비밀번호도 지운다. 사람이 `~/.config/hive-cli/allow.yaml`에 넣은 것만 열린다(에이전트는 이 파일을 고치지 않는다):

  ```yaml
  sshman:
    - tunnel add
    - tunnel rm
  ```

  환경변수나 플래그로는 열 수 없고, 파일 위치도 바꿀 수 없다(홈은 `$HOME`이 아니라 계정 정보에서 읽는다).
- 조회(`tunnel list`·`host list`)·`tunnel start`(-N)·`tunnel stop`·`tunnel open`은 열려 있다. 비밀번호 값은 어떤 출력에도 나오지 않는다.

## SSH 접속 시 비밀번호 자동 입력

SSH 비대칭 키 없이도, 호스트/터널 추가·수정 폼의 **비밀번호** 필드에 값을 입력해두면 접속 시 `sshpass`가
자동으로 입력해줍니다. **macOS·Linux만 지원하며 Windows는 아직 지원하지 않습니다.**

- 비밀번호는 평문으로 저장되지 않고 OS 키체인(macOS Keychain / Linux Secret Service)에만 저장됩니다.
  `config.json`에는 남지 않습니다.
- `sshpass`가 설치되어 있지 않으면 자동 입력을 건너뛰고 기존처럼 수동 입력 프롬프트로 접속하며,
  접속 후 상태줄에 미설치 안내가 표시됩니다. `./build.sh` 실행 시 자동 설치를 시도합니다(macOS: Homebrew,
  Linux: apt/dnf/pacman). 자동 설치가 안 되면 안내 문구를 따라 직접 설치하세요.
- 편집 화면에서는 저장된 비밀번호가 평문으로 보이지 않고 `(저장됨 — 변경하려면 새로 입력)`으로만
  표시됩니다. 이름을 바꿔도 저장된 비밀번호는 그대로 유지됩니다.
- 비밀번호만 따로 지우는 기능은 없습니다 — 해당 호스트/터널 항목을 삭제 후 다시 추가하세요.

## 터널 상태 아이콘

| 아이콘 | 상태 |
|--------|------|
| `●` (녹색) | Running — 포트 포워딩 활성 |
| `✗` (빨강) | Error — 마지막 연결 실패 |
| `○` (회색) | Stopped |

## 포트 충돌 자동 해결

같은 로컬 포트를 사용하는 터널을 여러 개 동시에 시작할 경우 (예: `DEV_vault`와 `STG_vault`가 모두 `18200` 포트 사용), 충돌 포트는 자동으로 사용 가능한 랜덤 포트로 교체됩니다.

```
터널 시작됨: STG_vault (포트 재배정: 18200→54892)
```

원본 설정은 변경되지 않으며 해당 실행 세션에만 적용됩니다.

## 브라우저로 터널 열기

포트 포워딩 터널(`-N`)이 **실행 중**일 때 `o` 키를 누르면 해당 터널의 로컬 포트를 기본 브라우저로 바로 엽니다.

```
DEV_vault  (-L 18200:...)  실행 중  →  o 키  →  http://localhost:18200
DEV_config (-L 8888:...)   실행 중  →  o 키  →  http://localhost:8888
```

터널이 중지 상태이면 먼저 `space` 로 시작한 뒤 `o` 를 누르세요.

## SFTP 사용 시 설정

터널을 통해 `localhost`로 SFTP 접속 시 아래와 같은 오류가 발생할 수 있습니다.

```
@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@
@    WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!     @
@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@
```

**원인:** 터널의 대상 서버가 바뀌면 `localhost`로 보이는 호스트 키가 달라집니다.  
터널 SSH 명령의 `StrictHostKeyChecking=no`는 터널 자체(bastion 연결)에만 적용되며,  
SFTP로 `localhost`에 접속하는 세션에는 적용되지 않습니다.

**해결:** `~/.ssh/config` 상단에 아래 블록을 추가합니다.

```
Host localhost 127.0.0.1
    StrictHostKeyChecking no
    UserKnownHostsFile /dev/null
```

`UserKnownHostsFile=/dev/null`로 localhost 접속 시 호스트 키를 저장하지 않으므로,  
터널 대상이 바뀌어도 키 충돌이 발생하지 않습니다.

---

## 설정 파일

| 경로 | 설명 |
|------|------|
| `~/.config/sshman/config.json` | 터널·호스트 목록 저장 |
| `~/.ssh/config` | SSH 호스트 설정 (읽기/쓰기) |
| `~/.ssh/sshman-sockets/` | ControlMaster 소켓 디렉터리 |

환경변수로 경로 재정의:

```bash
SSHMAN_CONFIG=/path/to/config.json sshman
SSHMAN_SSH_CONFIG=/path/to/ssh_config sshman
```

## 소스에서 빌드

```bash
git clone https://github.com/hive-ao/go-sshman.git
cd go-sshman
go mod tidy

# macOS
./build.sh

# Windows (PowerShell)
$env:GOOS="windows"; $env:GOARCH="amd64"
go build -ldflags="-s -w" -o dist\sshman-windows-amd64.exe .\cmd\

# 직접 실행
go run ./cmd/
```

Go 1.24+ 필요.
