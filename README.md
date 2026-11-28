# YouTube Player & Downloader

Wails v2.15 + Go 1.25 + React 19 기반 Windows 데스크톱 애플리케이션입니다.

> 현재 상태: Phase 1~3 앱 기반·플레이어·로컬 플레이리스트 및 Phase 4 다운로드 엔진 코드 구현. Windows 통합 검증은 아직 필요합니다.
> 다운로드 기능을 배포할 때는 콘텐츠 사용 권한 및 YouTube 정책을 별도로 확인해야 합니다.

## 기술 구성

- Wails v2.15 / Go 1.25+
- React 19, TypeScript, Ant Design v5, Tailwind CSS v4, Vite 5, Yarn 4
- SQLite (`modernc.org/sqlite`)
- YouTube IFrame Player API, yt-dlp, Deno, FFmpeg/FFprobe

## Windows 개발 환경

Windows 10/11 x64, Go 1.25+, Node.js 24+, Wails CLI v2.15 및 WebView2 Runtime이 필요합니다.

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\dev.ps1
```

최초 개발 실행 시 Yarn 패키지 설치, Windows 도구 다운로드 및 검증, 프론트엔드 빌드를 수행합니다. Wails CLI가 없다면 Go를 통해 설치합니다. `winget`이나 WebView2 Runtime 자체의 자동 설치는 현재 포함되지 않습니다.

`frontend/yarn.lock`은 Yarn 4가 `frontend`를 독립 프로젝트로 인식하도록 Git에 포함한 빈 초기 파일입니다. 첫 `corepack yarn install` 시 실제 의존성 잠금 정보가 기록되므로, 생성된 `frontend/yarn.lock`을 이후 버전 관리에 반영해야 합니다. 루트 디렉터리에 별도의 Yarn 프로젝트가 있어도 개발 스크립트는 `frontend` 내에서 설치를 진행합니다.

### 다운로드 실행 도구 준비

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\prepare-windows-tools.ps1
# 최신 배포 파일로 다시 준비
powershell -ExecutionPolicy Bypass -File .\scripts\prepare-windows-tools.ps1 -Force
```

yt-dlp, Deno, FFmpeg/FFprobe의 공식 릴리스 자산을 다운로드하고 SHA-256 체크섬을 확인합니다. 생성된 실행 파일과 manifest는 Git에 포함하지 않습니다. 빌드 시 Go `embed.FS`에 포함되고, 앱 실행 시 `%LOCALAPPDATA%` 기반 사용자 캐시 영역으로 복원됩니다.

## 빌드

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\build-windows.ps1
```

치지직 다운로더와 동일하게 앱 설치 프로그램 없이 Windows x64 단일 Portable EXE를 생성합니다. 기본 실행은 패치 버전을 증가시키고 `wails.json`과 `frontend/package.json`의 버전을 동기화합니다. 빌드 또는 패키징 실패 시 기존 버전 파일을 복원합니다.

```powershell
# 현재 버전 유지
powershell -ExecutionPolicy Bypass -File .\scripts\build-windows.ps1 -NoVersionBump
# 마이너/메이저 증가 (서로 동시에 지정할 수 없음)
powershell -ExecutionPolicy Bypass -File .\scripts\build-windows.ps1 -Minor
powershell -ExecutionPolicy Bypass -File .\scripts\build-windows.ps1 -Major
# 내장 도구를 다시 다운로드하고 검증하여 빌드
powershell -ExecutionPolicy Bypass -File .\scripts\build-windows.ps1 -RefreshTools
```

예: 현재 버전 0.1.0에서 기본 빌드 성공 시:

```text
build/portable/v0.1.1/
  YouTube-Player-Downloader-v0.1.1-portable.exe
  YouTube-Player-Downloader-v0.1.1-portable.exe.sha256
  release-metadata.json
```

EXE에는 프론트엔드, yt-dlp, Deno, FFmpeg, FFprobe 및 WebView2 설치 부트스트래퍼가 포함됩니다. WebView2 Runtime이 없는 PC에서는 런타임 설치 안내 및 인터넷 연결이 필요할 수 있습니다. 도구는 기존 사용자 캐시 위치에 자동 추출되며 SQLite 설정/재생목록/다운로드 기록은 기존 사용자 데이터 경로를 계속 사용합니다. 즉 설치 없는 배포 방식이며 USB에 데이터까지 저장하는 모드는 아닙니다.

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\verify-portable.ps1 -ReleaseDir .\build\portable\v0.1.1
powershell -ExecutionPolicy Bypass -File .\scripts\test-portable.ps1
```

검증 스크립트는 단일 amd64 PE, EXE 체크섬, 버전 리소스, 도구 manifest를 검사합니다. 코드 서명, 공개 릴리스 업로드 및 배포에 필요한 프로젝트/제3자 라이선스·고지 검토는 이 작업 범위에 포함하지 않습니다. 공개 배포 전에 해당 사항을 별도로 확인해야 합니다.

## 남은 검증

현재 작성 환경은 Linux/Go 1.23/Node 22이며 네트워크에서 의존성을 내려받을 수 없어 전체 Wails/TypeScript 빌드를 검증하지 못했습니다. 최초 Windows 개발 환경에서 `go mod tidy`(go.sum 생성)와 Yarn 설치(`frontend/yarn.lock`에 실제 잠금 정보 기록)를 완료하고 갱신된 잠금 파일을 버전 관리해야 합니다. Phase 1 체크리스트는 실제 Windows 검증 후 완료 처리합니다.

## 로컬 검증

```powershell
go test ./...
cd frontend
corepack yarn install
corepack yarn typecheck
corepack yarn build
```

기본 설정은 사용자 설정 디렉터리의 `YouTube Player & Downloader/data.sqlite3`에 저장됩니다. 테마, 기본 다운로드 폴더, 동시 다운로드 수를 관리합니다.

## 향후 개발 순서

`DEVELOPMENT_PLAN.md`의 YTP 작업 번호를 참고하세요. YouTube 재생 호환성은 Phase 0에서 별도로 검증해야 합니다.


## Phase 2 — YouTube 플레이어 (통합 검증 전)

- **플레이어** 메뉴에서 YouTube `watch`, `youtu.be`, `shorts`, `live`, `embed` 영상 URL을 재생 큐에 추가합니다. YouTube 플레이리스트 URL의 일괄 가져오기는 Phase 3에서 구현합니다.
- 공식 YouTube IFrame Player API로 재생·일시정지·탐색·볼륨 및 이전/다음 영상 제어를 수행합니다.
- 재생 큐는 한 곡 반복, 전체 반복, 셔플을 지원하며, 마지막 큐와 재생 위치를 SQLite에 저장합니다.
- 임베드 차단, 삭제/비공개, WebView2 Referer/클라이언트 식별 오류(153)를 구분하여 표시합니다.
- 외부 플레이어의 YouTube 인증·임베드 제한을 우회하지 않습니다. Windows 환경에서 Referer/Origin 호환성 확인이 필요합니다.

단위 검증:

```powershell
cd frontend
node --experimental-strip-types --test tests/playerModel.test.mjs
cd ..
go test ./...
```

`yarn typecheck`, `yarn build`, Windows `wails dev` 및 Portable 빌드는 실제 Windows 개발 환경에서 검증해야 합니다.

## Phase 3 — 로컬 플레이리스트 (Windows 검증 전)

- **플레이리스트** 메뉴에서 로컬 목록을 생성·이름 변경·삭제하고, YouTube 영상 URL을 추가하거나 제거합니다.
- 목록 내 영상은 드래그 또는 위·아래 버튼으로 순서를 변경합니다. 순서는 SQLite에서 관리하며 최대 100개 목록과 목록당 500개 영상으로 제한합니다.
- 목록 전체 또는 특정 영상을 누르면 기존 **플레이어**의 임시 재생 큐로 전달하여 재생하며, 로컬 목록 자체는 변경되지 않습니다.
- YouTube 재생목록 URL을 입력하면 yt-dlp `--flat-playlist --dump-single-json`으로 **메타데이터만 조회**합니다. 별도의 다운로드는 수행하지 않습니다.
- 이미 가져온 원본의 변경사항을 분석하면 새로 추가된 영상과 원본에서 사라진 로컬 영상을 표시합니다. **새 영상만 추가**를 명시적으로 선택하는 경우에만 기존 로컬 목록에 추가하며 삭제·순서 변경은 자동으로 덮어쓰지 않습니다.
- 목록 및 마지막 선택한 목록은 SQLite `schema_migrations` v3에 저장됩니다. 기존 앱 설정과 재생 큐 상태는 유지됩니다.

단위 테스트:

```powershell
cd frontend
node --experimental-strip-types --test tests/playerModel.test.mjs tests/playlistModel.test.mjs
cd ..
go test ./...
```

공개 YouTube 재생목록 분석은 실행 가능한 yt-dlp가 설치되어 있어야 합니다. 비공개/삭제/임베드 차단 영상은 가져오기나 재생이 제한될 수 있습니다.

## Phase 4 — 다운로드 관리자 (Windows 검증 전)

- **플레이어**의 영상 또는 **플레이리스트**의 개별/전체 영상에서 **다운로드** 탭으로 이동합니다. 다운로드 탭에서 별도로 YouTube 영상 URL을 입력하거나, 로컬 목록에서 원하는 영상을 선택할 수도 있습니다.
- 영상(MP4/MKV/WebM)과 MP3, 분할 가속 1/2/4/8, KiB/s 속도 제한, 영상 한 건의 시작·종료 구간 지정 다운로드를 지원하는 yt-dlp 명령을 구성합니다.
- **다운로드 탭**은 작업별 대기·진행·완료·실패·취소, 실시간 속도·용량·ETA, 개별/전체 취소와 실패 작업 재시도, 최종 파일 경로 복사를 지원합니다.
- 기본 저장 위치와 동시 다운로드 수는 설정 화면을 따릅니다. 동시 실행 수를 변경하면 진행 중인 작업을 중단하지 않고 이후 실행 슬롯부터 반영합니다.
- 종료 시 취소된 작업과 미완료 작업, 완료·실패 이력은 SQLite `schema_migrations` v4에 저장합니다. 예기치 않은 종료로 남은 작업은 다음 실행에서 실패 상태로 복원되어 사용자가 재시도할 수 있습니다.
- yt-dlp에서 나온 제목과 업로드 날짜를 FFmpeg stream copy로 MP3 `album`/`date` 태그에 기록합니다. 메타데이터 기록 실패 시 생성된 MP3를 보존하고 오류를 표시합니다.
- 파일명 충돌 방지, YouTube 영상 ID 검증, 동일한 작업의 중복 진행 방지, stdout/stderr의 민감한 서명 URL 비노출에 주의합니다.
- 일반 다운로드 실패는 yt-dlp의 기본 재시도(HTTP/fragment 각 최대 3회)와 수동 작업 재시도로 처리합니다. CHZZK 전용 서명 HLS 복구 코드는 YouTube에 사용하지 않습니다. 인증 및 스트림별 대체 다운로드는 Phase 5입니다.

### Phase 4 순수 로직 테스트

```powershell
# 작업 큐, yt-dlp 명령/진행률, 입력 검증, 기존 순수 Go 패키지
$env:GO111MODULE = "off"
go test ./internal/downloader ./internal/playlist ./internal/settings ./internal/toolchain ./internal/playback
# 프론트엔드 모델
node --experimental-strip-types --test frontend/tests/*.test.mjs
```

> 실제 Windows Wails에서 YouTube 다운로드와 MP3 메타데이터 동작은 아직 확인하지 않았습니다. 공개 서비스 배포 시에는 YouTube 정책 및 콘텐츠 권리를 검토해야 합니다.
