# CLAUDE.md - Bluff Online (dudo011/Dice-game) 개발 지침서

## 1. 프로젝트 개요
실물 보드게임 **블러프(Bluff / Liar's Dice)** 일반판을 모바일 웹 브라우저에서 실시간으로 즐길 수 있도록 구현하는 멀티플레이어 게임이다.
- 대상 인원: 2~6명 (사람 플레이어 + AI 봇 혼합 가능, 1인 솔로+봇 연습 모드 지원)
- 핵심 환경: 모바일 웹(React + Vite + TypeScript) + Supabase(PostgreSQL, Realtime, Edge Functions) + Vercel 배포
- 참조 문서:
  - `docs/prd.md`: 제품 요구사항 정의서 및 마일스톤
  - `docs/rules.md`: 블러프 일반판 공식 판정 규칙 명세 (확정본)
  - `supabase/migrations/001_initial_schema.sql`: DB 스키마 및 보안 정책

## 2. 핵심 보안 및 아키텍처 원칙
1. **비공개 주사위 철저 보호:**
   - `player_hands` 테이블은 클라이언트 직접 `SELECT`를 전면 차단(RLS 기본 DENY)한다.
   - 사람 플레이어 본인의 주사위는 반드시 Edge Function(`get-my-hand`)에서 `session_token` 해시 검증 후 본인 패만 반환한다.
   - 라운드 종료(블러프 선언) 시에만 서버가 전체 패를 집계해 `rooms.last_round_result`에 기록하여 공개한다.
2. **서버 권위적 판정 (Server-Authoritative):**
   - 주사위 난수 생성, 입찰 유효성 검증, 조커(`★` = `6`) 합산, 도전 판정, 차감 계산, 승패 확정은 모두 Supabase Edge Functions에서 수행한다.
3. **AI 봇 통합 처리:**
   - `players.is_bot = true`인 참가자는 서버 측 봇 엔진(`bot-turn`)이 `player_hands`를 내부 조회하여 확률·성향(`EASY`, `NORMAL`, `HARD`) 기반으로 자동 입찰/블러프 선언을 실행한다.
   - 봇 턴 실행 시 중복 트리거 방지를 위해 현재 `current_round`와 `current_turn_seat` 조건을 원자적으로 검증한다.

## 3. 권장 디렉터리 구조
```text
Dice-game/
├── CLAUDE.md
├── docs/
│   ├── prd.md
│   └── rules.md
├── supabase/
│   ├── migrations/
│   │   └── 001_initial_schema.sql
│   └── functions/
│       ├── create-room/index.ts
│       ├── join-room/index.ts
│       ├── add-bot/index.ts
│       ├── start-round/index.ts
│       ├── get-my-hand/index.ts
│       ├── place-bid/index.ts
│       ├── call-bluff/index.ts
│       └── bot-turn/index.ts
└── src/
    ├── types/game.ts
    ├── lib/
    │   ├── supabase.ts
    │   └── bluffValidator.ts
    ├── components/
    │   ├── QRModal.tsx
    │   ├── DiceCup.tsx
    │   ├── BidController.tsx
    │   └── TableStatus.tsx
    └── pages/
        ├── Home.tsx
        ├── Lobby.tsx
        └── GameRoom.tsx
```

## 4. 주사위 눈 매핑 규칙
- `1`, `2`, `3`, `4`, `5`: 일반 숫자
- `6`: 별(`★`, 조커)
- 자세한 입찰 전환 규칙(`ceil(N/2)`, `2N+1`) 및 차감 규칙은 반드시 `docs/rules.md`를 따른다.

## 5. 단계별 구현 순서
1. **1단계 (프로젝트 초기화):** Vite + React + TypeScript + Tailwind CSS 프로젝트 초기화 및 디렉터리 구성 (`docs/`, `supabase/migrations/001_initial_schema.sql` 보존).
2. **2단계 (방·대기실·봇 관리):** 방 생성(비밀번호 해시), QR코드 및 링크 입장, 닉네임 중복 방지, 최대 6명 제한, 호스트의 AI 봇 추가/제거 기능, 새로고침 재접속(`localStorage` 세션 토큰) 구현.
3. **3단계 (게임 엔진 & 보안):** `start-round`, `get-my-hand`, `place-bid`, `call-bluff` Edge Functions 구현 및 단위 테스트로 `docs/rules.md` 모든 경계 케이스 검증.
4. **4단계 (AI 봇 엔진):** `bot-turn` Edge Function 구현 (자연스러운 1~2초 딜레이, 난이도별 입찰/도전 로직, 연쇄 봇 턴 처리).
5. **5단계 (모바일 UI & 검증):** 한 손 조작에 최적화된 모바일 화면, 주사위 가리기/보기 토글, 라운드 결과 공개 모달 및 빌드 검증.
