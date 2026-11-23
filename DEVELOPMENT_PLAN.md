# YouTube Player & Downloader 개발 계획

기준 플랫폼: Windows 10/11 x64 · Wails v2.15 · Go 1.25+ · React 19

> Phase 1은 코드가 작성되었지만 Windows Wails 빌드 및 통합 검증 전이므로 미완료 상태입니다. `main` 기준 기능 브랜치에서 PR로 검토하며, CI는 승인 없이 실행하지 않습니다.

## Phase 0 — 기술 타당성 검증 (미착수)

- [ ] **YTP-001** Wails WebView2에서 YouTube IFrame 재생 및 Referer/Origin 확인
- [ ] **YTP-002** yt-dlp + Deno 영상/MP3 추출 가능 범위 검증
- [ ] **YTP-003** 영상 및 플레이리스트 URL 메타데이터 분석 검증

## Phase 1 — Wails 기반 구축 (진행 중)

### Unit A: 프로젝트 및 프론트엔드

- [ ] **YTP-101** Wails v2.15 신규 프로젝트 구성 — 로컬 스캐폴드 작성, Windows 빌드 미검증
- [ ] **YTP-102** React 19, TypeScript, Ant Design v5, Tailwind CSS v4 적용 — 구현, 의존성 설치/타입검사 미검증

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

### Unit C: 로컬 상태 복원

- [ ] **YTP-206** 마지막 재생 상태 복원 — SQLite 스키마 v2, Go 상태 모델·Wails 바인딩 및 재생 위치 주기 저장 구현. Go 모델 테스트 통과, SQLite 통합 테스트·Windows 실행 검증 대기

**Phase 2 완료 조건**

1. Windows Wails WebView2에서 YouTube IFrame API 로드 및 영상 재생 성공 (Referer·Origin 요구사항 확인)
2. 이전/다음·한 곡/전체 반복·셔플 및 영상 종료 전환 실기 동작 확인
3. 앱 재시작 후 재생 큐·현재 영상·볼륨·반복 설정·마지막 위치 복원 확인
4. `go test ./...`, 프론트엔드 테스트, `yarn typecheck`, `yarn build` 검증
5. `main` 기준 브랜치에서 개발 및 PR 반영, CI는 사용자 승인 전 미실행

> 참고: Phase 2에서 다루는 큐는 임시 재생 큐입니다. YouTube 플레이리스트 URL 가져오기·로컬 플레이리스트 편집은 Phase 3 범위입니다. 임베드 차단·비공개·오류 153은 사용자가 구분할 수 있도록 표시하며, 요청 헤더를 임의로 위조해 우회하지 않습니다.

## Phase 3 — 로컬 플레이리스트 (미착수)

- [ ] **YTP-301** Playlist SQLite 스키마
- [ ] **YTP-302** 생성·수정·삭제
- [ ] **YTP-303** 영상 추가·제거
- [ ] **YTP-304** 드래그 순서 변경
- [ ] **YTP-305** YouTube 플레이리스트 가져오기
- [ ] **YTP-306** 원본 변경사항 검토
- [ ] **YTP-307** 재생목록 복원

## Phase 4 — 다운로드 엔진 이식 (미착수)

- [ ] **YTP-401** 기존 Go 다운로드 엔진의 공통 부분 이식
- [ ] **YTP-402** YouTube 문자열 영상 ID 대응
- [ ] **YTP-403** 개별 동영상/MP3
- [ ] **YTP-404** 전체/선택 일괄 다운로드
- [ ] **YTP-405** Queue·동시 실행·가속·속도 제한
- [ ] **YTP-406** 구간 다운로드
- [ ] **YTP-407** MP3 메타데이터
- [ ] **YTP-408** 다운로드 진행·취소·복구 UI

## Phase 5 — 인증 및 복구 (미착수)

- [ ] **YTP-501** cookies.txt 인증
- [ ] **YTP-502** 인증 프로필 및 브라우저 쿠키 연동 검토
- [ ] **YTP-503** 접근 제한·인증 실패 구분
- [ ] **YTP-504** YouTube 스트림별 다운로드 복구
- [ ] **YTP-505** HLS/DASH 재시도 및 복구
- [ ] **YTP-506** 인증 정보/로그 보안

## Phase 6 — 테스트 및 배포 (미착수)

- [ ] **YTP-601** Go 테스트
- [ ] **YTP-602** TypeScript 타입검사/프론트엔드 빌드
- [ ] **YTP-603** 대용량 목록 처리 검증
- [ ] **YTP-604** Windows Portable 패키징
- [ ] **YTP-605** 단일 인스턴스 및 데이터 유지
- [ ] **YTP-606** 실제 Windows 배포 검증 및 사용자 가이드

## 현지 검증 기록

- 2026-11-23: 프로젝트 로컬 파일 작성. 당시 GitHub `MoonKim-isMe/yt-downloader` 접근이 불가능했으며, 이후 저장소 접근 권한을 확보하여 Phase 1 PR 작업을 진행했습니다.
- 2026-11-23: `GO111MODULE=off go test` 및 `go vet` — `internal/settings`, `internal/toolchain` 순수 Go 단위 테스트 통과. JSON 구성 파일 구문 검증 통과.
- 2026-11-23: 작업 환경 Linux, Go 1.23.2 및 Node 22.16.0. 요구 버전 미달이며 외부 패키지 레지스트리에 접근할 수 없어 전체 빌드 미실행. Go/Yarn 잠금 파일 생성도 보류.
- CI는 명시적 승인 전까지 실행하지 않음.
- 2026-11-23 Phase 2: URL·큐 순수 TS 테스트 6개, Go playback 단위 테스트 및 vet 통과. TSX는 TypeScript transpile 구문 검사 통과.
- 2026-11-23 Phase 2: `go test ./...`는 Go 1.25 도구체인 다운로드 네트워크 제한으로 실행 불가, `tsc --noEmit`은 React/Ant Design 의존성 미설치로 실패. Windows WebView2 실제 재생 검증 및 SQLite 통합 테스트 대기.
