# YouTube Player & Downloader 개발 계획

기준 플랫폼: Windows 10/11 x64 · Wails v2.15 · Go 1.25+ · React 19

> Phase 1~3의 구현 PR은 `main`에 반영되었으나 Windows Wails 통합 검증은 여전히 필요합니다. Phase 4 다운로드 엔진 코드를 구현하고 로컬 단위 테스트를 수행했습니다. CI는 사용자 승인 없이 실행하지 않습니다.

## Phase 0 — 기술 타당성 검증 (미착수)

- [ ] **YTP-001** Wails WebView2에서 YouTube IFrame 재생 및 Referer/Origin 확인
- [ ] **YTP-002** yt-dlp + Deno 영상/MP3 추출 가능 범위 검증
- [ ] **YTP-003** 영상 및 플레이리스트 URL 메타데이터 분석 검증

## Phase 1 — Wails 기반 구축 (진행 중)

### Unit A: 프로젝트 및 프론트엔드

- [ ] **YTP-101** Wails v2.15 신규 프로젝트 구성 — 로컬 스캐폴드 작성, Windows 빌드 미검증; Windows manifest XML 이름 및 기존 생성 파일 교정 처리 추가
- [ ] **YTP-102** React 19, TypeScript, Ant Design v5, Tailwind CSS v4 적용 — 구현, `frontend/yarn.lock` 프로젝트 경계 초기 파일 추가, 의존성 설치/타입검사 및 실제 lockfile 생성 미검증

### Unit B: Go IPC 및 SQLite

- [ ] **YTP-103** Go App → React Wails 바인딩, 실행 상태 조회 — 구현, 실제 Wails 실행 미검증
- [ ] **YTP-104** SQLite 앱 설정 마이그레이션·저장·복원 — 구현, 드라이버 설치/통합 테스트 미검증

### Unit C: 도구 번들 및 개발 진입점

- [ ] **YTP-105** yt-dlp/Deno/FFmpeg/FFprobe 해시 검증 다운로드 및 Windows 실행 도구 번들링 — 구현, Windows 실행 미검증

**Phase 1 완료 조건**

1. Windows 10/11에서 `scripts/dev.ps1` 실행 성공
2. React UI와 Wails Go 바인딩 정상 동작
3. SQLite 설정 변경 후 재시작 시 데이터 복원
4. SHA-256 도구 번들 생성/추출 및 버전 검사 정상
5. `go test ./...`, `yarn typecheck`, `yarn build`, Windows Wails 빌드 통과
6. `main` 기반 `gpt-feature/` 브랜치와 `main` 대상 PR 생성

## Phase 2 — YouTube 플레이어 (구현 중 · Windows 통합 검증 필요)

### Unit A: 영상 URL 및 IFrame API

- [x] **YTP-201** YouTube 영상 URL 처리 — watch/youtu.be/shorts/live/embed, 호스트·영상 ID 검증, 프론트엔드 단위 테스트 통과
- [ ] **YTP-202** YouTube IFrame Player API 연동 — 스크립트 로딩·이벤트·오류 153 진단 구현, Wails WebView2 재생 검증 대기

### Unit B: 재생 제어 및 재생 큐

- [ ] **YTP-203** 재생·일시정지·볼륨·이전/다음 제어 — UI 및 API 연결 구현, 실제 재생 검증 대기
- [ ] **YTP-204** 단일·전체 반복 및 셔플 — 전환 로직 테스트 통과, 실제 재생 검증 대기
- [ ] **YTP-205** 재생 큐 및 영상 종료 이벤트 — 영상 추가·선택·제거 및 다음 영상 재생 구현, WebView2 이벤트 검증 대기

- [ ] **YTP-208** 현재 재생 큐 드래그/방향키 재정렬 — 재생 위치·선택 항목·셔플 풀 및 이전 재생 이력 유지, 기존 재생 상태 저장 연동 및 회귀 테스트 작성; Windows 실기 검증 대기

### Unit C: 로컬 상태 복원

- [ ] **YTP-206** 마지막 재생 상태 복원 — SQLite 스키마 v2, Go 상태 모델·Wails 바인딩 및 재생 위치 주기 저장 구현. Go 모델 테스트 통과, SQLite 통합 테스트·Windows 실행 검증 대기

### Unit D: 공통 재생 패널

- [ ] **YTP-207** 좌측 네비게이션·중앙 페이지·우측 상시 플레이어/재생목록 레이아웃 및 메뉴 이동 중 플레이어 유지, 반복 재생·셔플 UI를 배경이 구분된 재생목록 상단에 배치, 현재 재생 중 메뉴에서 중앙 영상·우측 재생목록 표시, 영상별 카드 배경/간격과 영상 ID 숨김, 우측 플레이어 제목 숨김 및 재생·볼륨 아이콘 컨트롤, 우측 카드 동일 너비 및 컴팩트 재생목록 UI, 공통 페이지 헤더 및 현재 재생 중 메뉴 최상단 배치 — 코드 구현, Windows WebView2 화면·재생 검증 대기

**Phase 2 완료 조건**

1. Windows Wails WebView2에서 YouTube IFrame API 로드 및 영상 재생 성공 (Referer·Origin 요구사항 확인)
2. 이전/다음·한 곡/전체 반복·셔플 및 영상 종료 전환 실기 동작 확인
3. 앱 재시작 후 재생 큐·현재 영상·볼륨·반복 설정·마지막 위치 복원 확인
4. `go test ./...`, 프론트엔드 테스트, `yarn typecheck`, `yarn build` 검증
5. `main` 기준 브랜치에서 개발 및 PR 반영, CI는 사용자 승인 전 미실행

> 참고: Phase 2에서 다루는 큐는 임시 재생 큐입니다. YouTube 플레이리스트 URL 가져오기·로컬 플레이리스트 편집은 Phase 3 범위입니다. 임베드 차단·비공개·오류 153은 사용자가 구분할 수 있도록 표시하며, 요청 헤더를 임의로 위조해 우회하지 않습니다.

## Phase 3 — 로컬 플레이리스트 (구현 중 · Windows 통합 검증 필요)

### Unit A: SQLite 목록 모델 및 관리

- [ ] **YTP-301** Playlist SQLite 스키마 v3 — 목록·항목·선택 목록 테이블과 복원 테스트 구현; Go 1.25 의존성 통합 테스트 대기
- [ ] **YTP-302** 생성·이름 수정·삭제 — Wails Go 바인딩 및 React UI 구현; Windows 실기 테스트 대기
- [ ] **YTP-303** 영상 URL 추가·제거 — 영상 ID 유효성 검사, 중복 방지 및 트랜잭션 구현; UI 검증 대기

### Unit B: 재생 연동 및 순서 유지

- [ ] **YTP-304** 드래그 핸들 및 핸들 방향키로 순서 변경 — DB의 원자적 재정렬 및 프론트엔드 순서 모델 테스트 통과; 상세 목록 영상 ID·위/아래 버튼 숨김, 한 줄 일괄 액션 및 개별 카드/아이콘 UI 적용; Windows 실기 검증 대기
- [ ] **YTP-307** 재생목록 및 마지막 선택 목록 복원 — SQLite 선택 ID 및 플레이어 임시 재생 큐와 연결 구현; 재시작 검증 대기

### Unit C: YouTube 원본 가져오기/변경 검토

- [ ] **YTP-305** YouTube 재생목록 URL 가져오기 — yt-dlp flat JSON 메타데이터 분석 및 가져오기 확인 모달 구현; 내 플레이리스트 타이틀 아래의 전체 너비 재생목록 가져오기 버튼에서 URL 입력 모달 실행, 재생 큐와 일관된 목록 카드 및 좌측만 간소화된 빈 상태 일러스트 표시, 기존 하단 가져오기 카드 및 빈 목록 생성 버튼 제거; 실제 YouTube API/도구 연동 검증 대기
- [ ] **YTP-306** 원본 변경사항 검토 — 추가된 영상/원본에서 사라진 영상 비교, 새 영상만 추가, 로컬 순서·삭제 보존 구현; 실제 분석 데이터 검증 대기

### Unit D: 현재 재생 큐 저장

- [ ] **YTP-308** 우측 재생 큐를 이름을 지정해 새 로컬 플레이리스트로 저장 — 기존 SQLite 트랜잭션·중복 제외·순서 보존 및 목록 갱신 연결, 회귀 테스트 작성; 실행 검증 대기

**Phase 3 완료 조건**

1. Windows Wails에서 목록 CRUD, 영상 추가/제거 및 드래그/버튼 재정렬 성공
2. YouTube 재생목록 URL 분석·가져오기 및 이후 원본 변경사항 확인 동작
3. 원본에서 삭제된 항목을 로컬에서 자동 삭제하지 않으며 순서 변경이 유지됨
4. 앱 재시작 후 로컬 목록과 마지막 선택 목록, 플레이어 재생 큐 복원 성공
5. `go test ./...`, `yarn typecheck`, `yarn build`, Windows Wails 빌드 통과
6. `main` 기반 기능 브랜치에서 검증 결과와 `DEVELOPMENT_PLAN.md`를 포함한 PR 작성

> 재생목록별 최대 500개 영상/전체 최대 100개 목록. 가져오기는 기존 영상을 다운로드하지 않고 메타데이터만 조회합니다. 최대 영상 수를 초과하는 원본은 잘라 가져오며, 이때 원본 전체와 비교할 수 없음을 UI에 표시합니다. 플레이리스트 원본을 변경하거나 인증/제한을 우회하지 않습니다.

## Phase 4 — 다운로드 엔진 이식 (코드 구현 · Windows 통합 검증 대기)

### Unit A: 공통 다운로드 실행 엔진

- [ ] **YTP-401** CHZZK Downloader의 공통 yt-dlp 명령/진행률/큐 구조를 YouTube용 Go 패키지로 이식 — 입력 검증·실행·재시도·취소의 순수 Go 테스트 통과, 실제 도구 실행 검증 대기
- [ ] **YTP-402** YouTube 문자열 영상 ID 및 URL 지원 — 11자 영상 ID 검증·공식 URL 조합 테스트 통과, YouTube 실 다운로드 검증 대기
- [ ] **YTP-403** 개별 VOD/MP3 다운로드 — MP4/MKV/WebM 및 MP3 추출 명령·출력 파일 확인 구현, 실제 변환 검증 대기

### Unit B: 일괄 요청 및 동시 실행 제어

- [ ] **YTP-404** 로컬 재생목록 영상 전체·선택 다운로드, 플레이어 개별 다운로드 및 현재 재생 큐 VOD/MP3 전체 다운로드(재생목록 헤더 액션 행) — 다운로드 탭 UI·Go Wails API 연결 구현, 실기 검증 대기
- [ ] **YTP-405** Queue 동시 실행·1/2/4/8 조각 다운로드·속도 제한·실시간 동시 실행 수 변경 — 큐/명령 단위 테스트 통과, 대량 다운로드 검증 대기

### Unit C: 구간 및 MP3 메타데이터

- [ ] **YTP-406** 시작·종료 시각으로 영상/MP3 구간 다운로드 — `--download-sections` 명령 및 시각 검증 테스트 통과, 실제 파일 구간 검증 대기
- [ ] **YTP-407** MP3 앨범/날짜 기록 — yt-dlp 제목·업로드 날짜를 FFmpeg stream copy 메타데이터로 반영하고 실패 시 원본 파일 보존, Windows 실기 검증 대기

### Unit D: 다운로드 관리자 UI 및 작업 복원

- [ ] **YTP-408** 다운로드 대기·진행·완료·실패·취소, 개별/전체 취소, 재시도, 파일 경로/진행률/ETA 표시, SQLite 작업 이력 v4 및 앱 종료 후 미완료 작업을 재시도 가능한 상태로 복원 — 모델/경합 방지 테스트 통과, Windows 실기 검증 대기

**Phase 4 완료 조건**

1. Windows Wails에서 영상·MP3 개별/선택/전체 다운로드 정상 동작
2. 분할 다운로드·속도 제한·실시간 동시 실행 수 변경 및 취소 테스트
3. 영상과 MP3 구간 저장, MP3 앨범·날짜 확인
4. 재시작 후 완료 이력 보존, 중단 작업 재시도 및 중복 다운로드 방지 확인
5. `go test ./...`, `yarn typecheck`, `yarn build`, Windows Wails 빌드 통과
6. `main` 기반 `gpt-feature/` 브랜치와 한글 커밋·PR 생성. CI는 사전 승인 없이 실행하지 않음

> CHZZK 전용 `sourceURL`·서명 HLS 처리는 YouTube에 이식하지 않습니다. yt-dlp 기본 재시도와 작업 재등록은 Phase 4 범위이며, 인증 프로필 및 YouTube 스트림별 HLS/DASH 대체 처리·복구는 Phase 5에서 다룹니다. 권한이 있는 콘텐츠만 다운로드합니다.

## Phase 5 — 인증 및 복구 (코드 구현 · Windows 통합 검증 대기)

### Unit A: 인증 소스 및 프로필

- [ ] **YTP-501** `cookies.txt` 인증 — Netscape 형식·파일 크기·절대 경로 확인, yt-dlp `--cookies` 연결 구현; Windows 실제 계정 인증 테스트 대기
- [ ] **YTP-502** 인증 프로필 및 브라우저 쿠키 연동 — Chrome / Edge / Firefox / Brave 로컬 브라우저 쿠키 연결 및 다중 프로필 SQLite v5 저장·등록·삭제 UI 구현; 실기 쿠키 추출 검증 대기

### Unit B: 오류 식별 및 스트림 복구

- [ ] **YTP-503** 로그인 필요/비공개·멤버십/지역 제한/403/429/형식/네트워크 오류 분류 및 UI 안내 구현; 실제 YouTube 오류 메시지 회귀 확인 대기
- [ ] **YTP-504** YouTube 스트림별 복구 — HLS 조각 전송 실패에만 FFmpeg 기반 HLS 대체 다운로드 1회 시도, 인증·권한 오류는 재시도하지 않음; Windows 스트림 검증 대기
- [ ] **YTP-505** HLS/DASH 조각 재시도와 지수 백오프, 실패한 조각 건너뛰기 방지 구현; 여러 스트림 실기 검증 대기

### Unit C: 인증 정보·로그 보안

- [ ] **YTP-506** 앱 SQLite에는 쿠키 값 대신 프로필 ID·파일 경로 또는 브라우저 종류만 저장, 작업에는 프로필 ID만 보존, yt-dlp 원본 stderr/서명 URL은 사용자 오류에 노출하지 않도록 구현; Windows 사용 환경 검증 대기

**Phase 5 완료 조건**

1. Windows Wails에서 `cookies.txt` 등록·사용·삭제 및 브라우저 쿠키 연동 확인
2. 서로 다른 인증 프로필로 다운로드했을 때 계정·작업 간 혼용이 없는지 검증
3. 인증 필요/접근 거부/지역 제한/429 등 실제 오류 분류 결과 점검
4. HLS 및 DASH 연결 중단·조각 실패 복구와 단일 FFmpeg HLS 대체 시도 확인
5. 다운로드 이력·앱 로그에 쿠키 값, 서명 URL, 인증 헤더가 노출되지 않는지 검증
6. Go 테스트, 프론트엔드 테스트·타입 검사·빌드, Windows Wails 패키징 확인 후 완료 처리
7. `main` 기준 `gpt-feature/` 브랜치, 한글 커밋 및 `main` 대상 PR 작성. CI는 사전 승인 없이 실행하지 않음

> 브라우저 쿠키 접근은 사용자 PC의 브라우저 저장소와 OS 권한에 종속됩니다. YouTube 인증·지역·DRM 제한을 우회하지 않습니다. 임베드 플레이어 인증과 yt-dlp 다운로드 인증은 별개입니다.

## Phase 6 — 테스트 및 배포 (미착수)

- [ ] **YTP-601** Go 테스트
- [ ] **YTP-602** TypeScript 타입검사/프론트엔드 빌드
- [ ] **YTP-603** 대용량 목록 처리 검증
- [ ] **YTP-604** Windows Portable 패키징
- [ ] **YTP-605** 단일 인스턴스 및 데이터 유지
- [ ] **YTP-606** 실제 Windows 배포 검증 및 사용자 가이드

## 현지 검증 기록

- 2026-11-23: 프로젝트 로컬 파일 작성. GitHub `MoonKim-isMe/yt-downloader` 조회 404로 원격 브랜치·PR 생성 불가.
- 2026-11-23: `GO111MODULE=off go test` 및 `go vet` — `internal/settings`, `internal/toolchain` 순수 Go 단위 테스트 통과. JSON 구성 파일 구문 검증 통과.
- 2026-11-23: 작업 환경 Linux, Go 1.23.2 및 Node 22.16.0. 요구 버전 미달이며 외부 패키지 레지스트리에 접근할 수 없어 전체 빌드 미실행. Go/Yarn 잠금 파일 생성도 보류.
- CI는 명시적 승인 전까지 실행하지 않음.

- 2026-11-23 Phase 2: YouTube URL 및 재생 큐 순수 TypeScript 테스트 6건 통과 (`node --experimental-strip-types --test frontend/tests/playerModel.test.mjs`). `GO111MODULE=off go test ./internal/playback` 및 `go vet ./internal/playback` 통과.
- 2026-11-23 Phase 2: React IFrame 플레이어 연결, SQLite 재생 상태 저장 및 Go API 작성. Windows WebView2 테스트, 외부 라이브러리 설치가 필요한 전체 Go/TypeScript 빌드 미검증. Phase 1의 미완료 상태와 Phase 0 기술 타당성 검증은 그대로 유지.

- 2026-11-23 Phase 3: `GO111MODULE=off go test ./internal/playlist ./internal/settings ./internal/toolchain` 및 `go vet` 통과. 프론트엔드 순수 모델 테스트(기존 Phase 2 포함) 10개 통과. TS/TSX 구문 검사 통과.
- 2026-11-23 Phase 3: SQLite 드라이버/ Wails / React 의존성 및 Windows WebView2 테스트가 없는 현재 환경에서 통합 빌드 미검증. CI 실행하지 않음.

- 2026-11-23 Phase 4: `GO111MODULE=off go test -race ./internal/downloader`, `GO111MODULE=off go vet ./internal/downloader` 통과. 기존 순수 Go 패키지(`playlist`, `settings`, `toolchain`, `playback`) 단위 테스트 및 vet 통과.
- 2026-11-23 Phase 4: `node --experimental-strip-types --test frontend/tests/*.test.mjs` 15건 통과. 변경 TS/TSX TypeScript transpile 구문 진단 0건.
- 2026-11-23 Phase 4: `GOTOOLCHAIN=local go test ./...` 실행 불가 — Go 1.25 요구 대비 현지 Go 1.23.2. React/Ant Design 의존성 미설치로 `yarn typecheck`/`yarn build`, Windows Wails 실기 및 SQLite v4 통합 테스트 미검증.
- 2026-11-23 Phase 4: 인증·전용 서명 스트림 우회 로직을 추가하지 않고 일반 재시도만 구현. CI 실행하지 않음.

- 2026-11-24 Phase 5: 다중 인증 프로필(SQLite v5, 등록·조회·삭제), `cookies.txt`/브라우저 쿠키 선택, 다운로드 요청별 프로필 ID 및 실행 시 인증 소스 재확인 코드와 회귀 테스트 작성.
- 2026-11-24 Phase 5: 인증/접근 오류 코드 분류와 원문 stderr 비노출, 조각 재시도 지수 백오프 및 HLS 오류 발생 시 FFmpeg 대체 시도 1회 구현. 실제 Windows Wails/YouTube 및 전체 프로젝트 빌드 검증 대기. CI 실행하지 않음.
- 2026-11-24 Phase 5 후속 수정: `internal/persistence/database.go` `Open()`의 성공 반환값에 `nil`을 추가하여 Wails 바인딩 생성 중 Go 컴파일 반환값 개수 오류를 수정. 소스 정적 확인 완료; Windows `go mod tidy`/Wails 바인딩 재실행 검증 대기. CI 실행하지 않음.
- 2026-11-24 Phase 1 YTP-105 후속 수정: Deno Windows 배포 체크섬의 PowerShell `Get-FileHash | Format-List` 형식을 파일명 및 SHA256 알고리즘 검증과 함께 처리하도록 `prepare-windows-tools.ps1` 수정. 기존 GNU 체크섬·단일 해시 포맷과 SHA-256 비교 유지; Windows 다운로드 실기 검증 대기. CI 실행하지 않음.
- 2026-11-24 Phase 1 YTP-102 후속 수정: 상위 디렉터리의 Yarn 프로젝트 탐지로 `frontend` 설치가 차단되는 문제를 방지하기 위해 `frontend/yarn.lock` 빈 프로젝트 경계 파일을 Git에 추가. 첫 Windows Yarn 설치에서 실제 잠금 정보 생성 및 전체 빌드 검증 대기. CI 실행하지 않음.
- 2026-11-24 Phase 1 YTP-101 후속 수정: `wails.json`의 name/productName에서 XML에 안전하지 않은 `&`를 `and`로 변경하고, Windows 개발/빌드 진입점에서 기존 생성 manifest의 잘못된 앱 이름을 제한적으로 교정하도록 구현. 화면 제목·SQLite 및 WebView2 데이터 경로·출력 EXE 이름 유지. Windows PowerShell/Wails 빌드 실기 검증 대기. CI 실행하지 않음.

- 2026-11-24 UI 정리 YTP-207/308: 세 영역 레이아웃, 메뉴 이동 시 플레이어 유지, 현재 큐의 새 로컬 목록 저장 및 즉시 목록 갱신 구현. 소스 변경 검토 및 SQLite 회귀 테스트 작성; 현지 실행 환경은 GitHub DNS 접근 불가, Go 1.23.2 및 Node 22.16.0으로 요구 버전 미달. 전체 타입 검사·빌드·Windows 실기 및 Go 테스트 미실행. CI는 수동 실행하지 않음.

- 2026-11-24 YTP-207 후속 UI 정리: 반복 재생 및 셔플 컨트롤을 현재 영상 카드에서 재생목록 카드 상단으로 이동. 기존 상태 및 이벤트 처리 유지, 변경 위치 정적 검토; 타입 검사·빌드 및 Windows 화면 검증 대기. CI 수동 실행하지 않음.

- 2026-11-24 YTP-207 후속 UI 정리: 재생목록 안내 문구 제거, 반복/셔플 설정 영역을 구분선 대신 배경과 라운드 처리로 분리. 현재 재생 중 메뉴 추가 및 CSS 기반 중앙 영상/우측 목록 배치로 동일 플레이어 DOM 유지. 변경 구조 및 이벤트 핸들러 정적 검토; 타입 검사·빌드·Windows 화면 및 재생 검증 대기. CI 수동 실행하지 않음.

- 2026-11-24 YTP-207 후속 UI 정리: 우측 재생목록의 개별 영상에 배경·테두리·8px 간격을 적용하고 기본 리스트 구분선 및 영상 ID 표시 제거. 제목 미확인 영상도 ID 대신 순번 기반 대체 제목 표시. 라이트/다크 및 선택/호버 상태 스타일 분리, 기존 재생·다운로드·제거 로직 유지. 소스 정적 검토; 타입 검사·빌드·Windows 화면 검증 대기. CI 수동 실행하지 않음.

- 2026-11-24 YTP-207 후속 UI 정리: 우측 플레이어 카드 제목 숨김(중앙 현재 재생 중 화면에서는 유지), 이전·재생/일시정지·다음·볼륨 텍스트를 SVG 아이콘으로 변경. 접근성 레이블, 기존 이벤트 처리 및 볼륨 슬라이더 유지, 0% 볼륨 아이콘 구분. 의존성 추가 없음. 소스 정적 검토; 타입 검사·빌드·Windows 화면 검증 대기. CI 수동 실행하지 않음.

- 2026-11-24 YTP-207 후속 UI 정리: 세로 레이아웃의 align-items:start 잔존으로 인한 카드 폭 불일치 가능성을 제거하고 양쪽 카드 및 영역의 너비 100% 지정. 재생목록을 중립 톤 배경, 선택 항목의 얇은 악센트 바, 제목 최대 두 줄, 상태 점 및 개별 재생/다운로드/제거 아이콘으로 정리. 반복/셔플 설정과 헤더 버튼의 밀도 및 라이트/다크 색상 개선. 이벤트·내부 ID 유지. 소스 정적 검토; 타입 검사·빌드·Windows 화면 검증 대기. CI 수동 실행하지 않음.

- 2026-11-24 YTP-207 후속 UI 정리: 모든 메뉴가 동일한 공통 헤더 및 페이지 그리드를 사용하도록 변경. 현재 재생 중 메뉴 최상단 배치, 영상 카드 중복 제목 제거, 헤더 자동 높이 및 콘텐츠 상단 간격 10px 적용. CSS 그리드 배치로 동일 PlayerPanel/YouTubeFrame 유지, 초기 선택 메뉴는 기존 플레이어 유지. 소스 정적 검토; 타입 검사·빌드·Windows 화면 및 재생 검증 대기. CI 수동 실행하지 않음.

- 2026-11-24 YTP-404 후속: 우측 재생목록 상단 전체 다운로드 드롭다운에서 VOD(MP4) 또는 MP3 선택 후 현재 큐 전체를 기존 다운로드 API에 직접 등록. 기존 다운로드 옵션 초기값(가속 2, 속도 제한 없음, 인증 프로필 없음, 전체 영상) 적용, 영상 ID 중복 제거 및 순서 보존, 등록 중 중복 클릭 방지·오류 안내. 모델 회귀 테스트 작성 및 소스 정적 검토; 타입 검사·빌드·Windows 실제 다운로드 검증 대기. CI 수동 실행하지 않음.

- 2026-11-24 YTP-404 후속 UI 정리: 전체 다운로드 드롭다운을 목록 저장·전체 비우기와 동일한 재생목록 헤더 액션 행으로 이동하고 동일한 소형 텍스트 버튼 스타일 적용. 좁은 폭에서 헤더 제목만 줄바꿈 가능하도록 구성하고 액션 그룹은 한 행 유지. 오류 안내는 본문에 유지, 다운로드 요청 및 기존 이벤트 처리 미변경. 소스 정적 검토; 타입 검사·빌드·Windows 화면 검증 대기. CI 수동 실행하지 않음.

- 2026-11-25 YTP-208/305: 현재 재생 큐의 드래그/방향키 순서 변경, 중복 영상의 인덱스 기반 선택 유지 및 셔플/이력 인덱스 재매핑, 재생 선택 키에서 큐 인덱스 의존 제거. 내 플레이리스트 가져오기 모달 전환 및 기존 분석/검토 흐름 유지. 회귀 테스트 포함 playerModel 테스트 8건 통과(Node 22.16.0, 원격 blob SHA 일치 확인), playerModel 단독 strict 타입 검사 통과. GitHub DNS 접근 불가로 의존성 포함 전체 타입 검사·빌드 및 Windows WebView2 검증 대기. CI 수동 실행하지 않음.

- 2026-11-25 YTP-305 후속 UI 정리: 가져오기 버튼을 내 플레이리스트 카드 타이틀 아래, 저장 목록 위로 이동하고 전체 너비 및 하단 12px 여백 적용. 기존 모달 및 이벤트 처리 유지. 소스 정적 확인; 전체 타입 검사·빌드 및 Windows 화면 검증 대기. CI 수동 실행하지 않음.

- 2026-11-25 YTP-305 후속 UI 정리: 내 플레이리스트의 헤더 높이/여백/개수 표시, 가져오기 버튼 및 선택 목록 카드를 우측 재생 큐의 중립 톤·선택 강조 스타일에 맞춰 컴팩트하게 정리. 라이트/다크 색상과 키보드 포커스 표시 적용. 빈 상태는 좌측에만 간소화된 일러스트를 표시하고 우측은 텍스트 안내로 변경. 기존 가져오기/선택 이벤트 유지. 소스 정적 확인; 전체 타입 검사·빌드 및 Windows 화면 검증 대기. CI 수동 실행하지 않음.

- 2026-11-25 YTP-304 후속 UI 정리: 저장된 플레이리스트 상세 카드의 안내 문구 및 영상 ID(제목 미확인 시 순번 대체), 위/아래 버튼 제거. 드래그 핸들과 키보드 방향키 이동 유지, 행 전체 드롭 및 대상 강조 적용. 전체 다운로드/전체 재생과 개별 재생/다운로드/제거 액션을 각각 한 행에 배치하고 우측 재생 큐와 일관된 아이콘·중립 톤 카드·라이트/다크 스타일 적용. 기존 API 및 내부 ID 유지. 소스 정적 확인; 전체 타입 검사·빌드 및 Windows 화면 검증 대기. CI 수동 실행하지 않음.
