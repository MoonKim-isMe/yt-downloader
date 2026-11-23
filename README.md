# YouTube Player & Downloader

Wails v2.15 + Go 1.25 + React 19 기반 Windows 데스크톱 애플리케이션입니다.

> 현재 상태: Phase 2 플레이어 코드 구현 중이며 Windows WebView2 통합 검증 전입니다. 로컬 플레이리스트와 다운로드는 후속 Phase에서 진행합니다.
> 다운로드 기능을 배포할 때는 콘텐츠 사용 권한 및 YouTube 정책을 별도로 확인해야 합니다.

## 기술 구성

- Wails v2.15 / Go 1.25+
- React 19, TypeScript, Ant Design v5, Tailwind CSS v4, Vite 5, Yarn 4
- SQLite (`modernc.org/sqlite`)
- 이후 개발: YouTube IFrame Player API, yt-dlp, Deno, FFmpeg/FFprobe

## Windows 개발 환경

Windows 10/11 x64, Go 1.25+, Node.js 24+, Wails CLI v2.15 및 WebView2 Runtime이 필요합니다.

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\dev.ps1
```

최초 개발 실행 시 Yarn 패키지 설치, Windows 도구 다운로드 및 검증, 프론트엔드 빌드를 수행합니다. Wails CLI가 없다면 Go를 통해 설치합니다. `winget`이나 WebView2 Runtime 자체의 자동 설치는 현재 포함되지 않습니다.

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

빌드 결과는 `build/bin/yt-downloader.exe`입니다. 설치/업데이트/릴리스 포맷 자동화는 Phase 6에서 검증합니다.

## 남은 검증

현재 작성 환경은 Linux/Go 1.23/Node 22이며 네트워크에서 의존성을 내려받을 수 없어 전체 Wails/TypeScript 빌드를 검증하지 못했습니다. 최초 Windows 개발 환경에서 `go mod tidy`(go.sum 생성)와 Yarn 설치(yarn.lock 생성)를 완료하고 잠금 파일을 버전 관리해야 합니다. Phase 1 체크리스트는 실제 Windows 검증 후 완료 처리합니다.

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
