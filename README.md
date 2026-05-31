# sshman

SSH 터널 관리 + SSH 접속을 위한 TUI 도구 (Go + bubbletea)  
macOS · Windows 지원

## 기능

- **터널 관리** — `-N` 포트 포워딩 터널을 Space 한 번으로 시작/중지
- **브라우저 열기** — 터널이 실행 중일 때 `o` 키로 `http://localhost:포트` 를 기본 브라우저에서 바로 오픈
- **포트 충돌 자동 해결** — 이미 사용 중인 포트는 자동으로 랜덤 포트로 재배정
- **SSH 접속** — Hosts 탭에서 `~/.ssh/config` 호스트로 바로 접속
- **필터링** — `/` 키로 터널·호스트 즉시 검색

## 빌드 및 설치

### macOS (소스 빌드 후 설치)

```bash
# 1. 빌드 (dist/ 에 arm64·amd64 바이너리 생성)
./build.sh

# 2. 설치 — Apple Silicon (M1/M2/M3/M4)
cp dist/sshman-darwin-arm64 /usr/local/bin/sshman
chmod +x /usr/local/bin/sshman

# 2. 설치 — Intel Mac
cp dist/sshman-darwin-amd64 /usr/local/bin/sshman
chmod +x /usr/local/bin/sshman
```

> **Gatekeeper 경고 시** (처음 실행할 때 "개발자를 확인할 수 없음" 메시지):
> ```bash
> xattr -dr com.apple.quarantine /usr/local/bin/sshman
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
sshman
```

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
| `ctrl+k` | 모든 터널 한 번에 중지 |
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
git clone ...
cd sshman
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
