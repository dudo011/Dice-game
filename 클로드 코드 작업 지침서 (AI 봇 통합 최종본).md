# CLAUDE.md - Bluff Online 개발 지침서

이 문서는 AI 코딩 에이전트(Claude Code)가 `dudo011/Dice` 저장소에서 **보드게임 블러프(Bluff) 일반판 모바일 웹 멀티플레이어 및 AI 대전 게임**을 구현할 때 준수해야 하는 프로젝트 컨텍스트 및 아키텍처 기준서입니다.

## 1. 프로젝트 목표 및 핵심 제약
- **목표:** 실물 보드게임 '블러프(Bluff)' 일반판을 2~6명의 지인이 모바일 웹 브라우저로 실시간 플레이하거나, 혼자서 AI 봇(컴퓨터)을 추가해 대전할 수 있도록 구현한다.
- **규칙 기준:** `docs/rules.md`에 정의된 **확정된 일반판 규칙**을 100% 그대로 구현한다.
- **비영리/오리지널 디자인:** 원작의 로고, 일러스트, 상표, 규칙서 원문을 복제하지 않고 깔끔한 자체 제작 UI(Tailwind CSS + Lucide Icons)를 사용한다.
- **모바일 퍼스트:** 세로 화면(Portrait) 기준 한 손 조작이 편한 반응형 UI로 설계한다.

## 2. 기술 스택
- **Frontend:** React 18+, TypeScript, Vite, Tailwind CSS, `qrcode.react`, `lucide-react`
- **Backend / Realtime:** Supabase (PostgreSQL, Realtime Subscriptions, Edge Functions)
- **Deployment:** Vercel

## 3. 절대 준수 보안 및 아키텍처 원칙
1. **서버 권위(Server-Authoritative) 구조:**
   - 주사위 난수 생성, 입찰 유효성 검증, 블러프 판정, 주사위 차감, AI 봇 의사결정은 **절대 클라이언트에서 처리하지 않는다.** 모든 상태 변경은 Supabase Edge Functions(`supabase/functions/*`)를 통해서만 수행한다.
2. **비공개 데이터 완전 격리 (Anti-Cheating):**
   - `player_hands` 테이블은 클라이언트에서 직접 `SELECT` 할 수 없도록 RLS를 전면 차단(`USING (false)`)한다.
   - 플레이어는 오직 자신의 `session_token`을 담아 **`get-my-hand` Edge Function**을 호출하여 서버 검증 후 본인의 주사위 배열만 받아온다.
   - 라운드 종료(도전 발생) 시에만 서버(`call-bluff`)가 모든 주사위(봇 포함)를 취합하여 `rooms.last_round_result` JSONB 컬럼에 기록함으로써 전체 공개한다.
3. **세션 유지 및 재접속:**
   - 플레이어 입장 시 `session_token`을 발급해 클라이언트 `localStorage`에 저장한다.
   - 새로고침이나 모바일 화면 꺼짐 후 재접속 시 `get-my-hand` 및 `rooms`/`players` 상태 구독을 통해 기존 좌석과 주사위 상태로 즉시 복구되어야 한다.

## 4. AI 봇 설계 기준 (서버 사이드 휴리스틱 AI)
- 외부 유료 LLM API 대신 서버 측 TypeScript 모듈(`supabase/functions/_shared/botEngine.ts`)로 구현한다.
- **턴 연쇄 처리:** `start-round` 또는 `place-bid` 이후 다음 차례(`current_turn_seat`) 플레이어가 `is_bot === true`인 경우, 서버에서 짧은 연출 지연(약 1~1.5초) 후 봇의 입찰 또는 도전(`call-bluff`)을 자동 실행한다. 연속으로 봇 턴이 이어질 경우 루프 또는 재귀 호출로 사람 턴이나 라운드 종료가 될 때까지 처리하며, `turn_version`으로 중복 실행을 방지한다.
- **의사결정 알고리즘:**
  - 봇 본인의 주사위 패(`player_hands`) + 테이블 전체 남은 주사위 수(`totalDice`)를 기반으로 현재 입찰의 수학적 기대값을 계산한다.
  - 기대값 대비 직전 입찰이 과도하게 높으면 `BLUFF`를 선언하고, 그렇지 않으면 자신의 패에 유리한 유효 입찰 중 최소/적정 단계 입찰을 선택한다. (`bot_personality`: `CONSERVATIVE`, `BALANCED`, `AGGRESSIVE`에 따라 도전 임계값 가중치 부여)

## 5. 표준 디렉터리 구조
```text
Dice/
├── CLAUDE.md                     # 본 지침서
├── docs/
│   ├── prd.md                    # 제품 요구사항 정의서
│   └── rules.md                  # 블러프 일반판 판정 알고리즘 명세 (확정본)
├── supabase/
│   ├── migrations/
│   │   └── 001_initial_schema.sql
│   └── functions/
│       ├── _shared/
│       │   ├── rules.ts          # 서버 공용 입찰/판정 규칙 엔진
│       │   └── botEngine.ts      # AI 봇 확률 기반 의사결정 엔진
│       ├── create-room/index.ts  # 방 생성, 비밀번호 해싱, 호스트 토큰 발급
│       ├── join-room/index.ts    # 비밀번호 검증, 좌석 배정(최대 6명), 토큰 발급
│       ├── manage-bot/index.ts   # 대기실 내 AI 봇 추가/제거 (호스트 전용)
│       ├── get-my-hand/index.ts  # session_token 검증 후 본인 주사위만 반환
│       ├── start-round/index.ts  # 서버 난수 주사위 굴림 및 개별 배분 (선 플레이어가 봇이면 봇 턴 트리거)
│       ├── place-bid/index.ts    # 입찰 유효성 검증, 턴 전환, 다음 턴 봇 자동 실행
│       └── call-bluff/index.ts   # 전체 주사위 공개, 승패/차감 판정, 게임 종료 처리
└── src/
    ├── types/game.ts
    ├── lib/
    │   ├── supabase.ts
    │   └── bluffRules.ts         # UI용 입찰 가능 범위 계산 (docs/rules.md와 동일)
    ├── components/
    │   ├── QRModal.tsx
    │   ├── DiceCup.tsx
    │   ├── BidController.tsx
    │   └── TableStatus.tsx
    └── pages/
        ├── Home.tsx
        ├── Lobby.tsx             # 대기실 (QR 모달, AI 봇 추가/삭제 버튼 포함)
        └── GameRoom.tsx
```

## 6. 단계별 구현 순서 (Step-by-Step)
Claude Code는 아래 순서대로 작업을 진행하며 각 단계마다 빌드 에러가 없는지 검증한다.
1. **프로젝트 초기화:** Vite + React + TypeScript + Tailwind CSS 템플릿 구성 및 패키지(`@supabase/supabase-js`, `qrcode.react`, `lucide-react`) 설치.
2. **DB 스키마 확인:** `supabase/migrations/001_initial_schema.sql` 검토 및 타입 연동 (`is_bot`, `bot_personality` 포함).
3. **공통 타입 및 규칙/봇 엔진:** `docs/rules.md`에 명시된 판정 규칙과 확률 기반 `botEngine.ts` 구현.
4. **Edge Functions 구현:** `create-room`, `join-room`, `manage-bot`, `get-my-hand`, `start-round`, `place-bid`, `call-bluff` 7개 서버 함수 구현.
5. **프런트엔드 화면 구현:** `Home` $\rightarrow$ `Lobby` (AI 봇 추가/제거 UI 포함) $\rightarrow$ `GameRoom` (실시간 구독 및 재접속 복구 포함) 구현.