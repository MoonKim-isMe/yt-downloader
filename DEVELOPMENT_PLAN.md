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

## Phase 2 — YouTube 플레이어 (미착수)

- [ ] **YTP-201** YouTube 영상 URL 처리
- [ ] **YTP-202** IFrame Player API 연동
- [ ] **YTP-203** 재생·일시정지·볼륨·이전/다음 제어
- [ ] **YTP-204** 단일·전체 반복 및 셔플
- [ ] **YTP-205** 재생 큐 및 영상 종료 이벤트
- [ ] **YTP-206** 마지막 재생 상태 복원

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
