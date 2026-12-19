-- Bluff Online (dudo011/Dice-game) Initial Database Schema (v1.1 - AI Bot Support Included)
-- PostgreSQL / Supabase Migration Script

-- ==========================================
-- 1. 게임방 테이블 (공개 실시간 동기화 영역)
-- ==========================================
CREATE TABLE rooms (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_code VARCHAR(6) UNIQUE NOT NULL,           -- QR URL 및 수동 입장용 6자리 코드
  password_hash TEXT NOT NULL,                    -- 방 비밀번호 해시 (평문 저장 금지)
  host_player_id UUID,                            -- 방장 식별자 (players.id 참조)
  status VARCHAR(20) NOT NULL DEFAULT 'WAITING',  -- WAITING | PLAYING | REVEAL | FINISHED
  current_round INT NOT NULL DEFAULT 0,
  current_turn_seat INT,                          -- 현재 차례인 플레이어 좌석 번호 (0~5)
  current_bid JSONB,                              -- 예: {"player_id": "...", "count": 4, "face": 3} (★은 6으로 매핑)
  last_round_result JSONB,                        -- 라운드 종료 시 전체 주사위 공개 및 차감 결과
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '6 hours')
);

CREATE INDEX idx_rooms_room_code ON rooms(room_code);
CREATE INDEX idx_rooms_expires_at ON rooms(expires_at);

-- ==========================================
-- 2. 참가자 테이블 (공개 상태 정보 - 사람 및 AI 봇 통합)
-- ==========================================
CREATE TABLE players (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  nickname VARCHAR(20) NOT NULL,
  seat_index INT NOT NULL CHECK (seat_index >= 0 AND seat_index <= 5), -- 시계 방향 턴 순서 (0~5)
  dice_count INT NOT NULL DEFAULT 5 CHECK (dice_count >= 0 AND dice_count <= 5), -- 남은 주사위 개수 (0이면 탈락)
  is_bot BOOLEAN NOT NULL DEFAULT FALSE,          -- AI 봇 플레이어 여부
  bot_difficulty VARCHAR(10) CHECK (bot_difficulty IN ('EASY', 'NORMAL', 'HARD') OR bot_difficulty IS NULL),
  is_connected BOOLEAN NOT NULL DEFAULT TRUE,     -- 재접속 상태 표시 (봇은 항상 TRUE)
  session_token_hash TEXT,                        -- 사람 참가자용 재접속 인증 토큰 해시 (봇은 NULL)
  joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE(room_id, seat_index),
  UNIQUE(room_id, nickname),
  CONSTRAINT chk_bot_or_human_auth CHECK (
    (is_bot = TRUE AND session_token_hash IS NULL) OR
    (is_bot = FALSE AND session_token_hash IS NOT NULL AND bot_difficulty IS NULL)
  )
);

CREATE INDEX idx_players_room_id ON players(room_id);

-- ==========================================
-- 3. 개인 주사위 패 테이블 (엄격한 비공개 영역)
-- ==========================================
-- 주의: 클라이언트 직접 SELECT를 원천 차단하며, 본인 주사위는 Edge Function(get-my-hand)에서
-- session_token 검증 후 반환하고, 봇 주사위는 서버 엔진(bot-turn) 내부에서만 조회합니다.
CREATE TABLE player_hands (
  player_id UUID PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  round_number INT NOT NULL,
  dice_values INT[] NOT NULL,                     -- 예: [1, 4, 6, 6, 2] (1~5: 일반 눈, 6: ★ 조커)
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_player_hands_room_round ON player_hands(room_id, round_number);

-- ==========================================
-- 4. 입찰 히스토리 로그 (감사, AI 봇 판단 근거 및 재접속 맥락 복구용)
-- ==========================================
CREATE TABLE round_bids (
  id BIGSERIAL PRIMARY KEY,
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  round_number INT NOT NULL,
  player_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
  bid_count INT NOT NULL CHECK (bid_count >= 1),
  bid_face INT NOT NULL CHECK (bid_face >= 1 AND bid_face <= 6), -- 1~5: 숫자, 6: ★
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_round_bids_room_round ON round_bids(room_id, round_number);

-- ==========================================
-- 5. 보안 정책 (RLS: Row Level Security)
-- ==========================================
ALTER TABLE rooms ENABLE ROW LEVEL SECURITY;
ALTER TABLE players ENABLE ROW LEVEL SECURITY;
ALTER TABLE player_hands ENABLE ROW LEVEL SECURITY;
ALTER TABLE round_bids ENABLE ROW LEVEL SECURITY;

-- 공개 동기화 테이블 읽기 허용 (모든 쓰기는 Edge Function Service Role Key로만 수행)
CREATE POLICY "Public read rooms" ON rooms FOR SELECT USING (true);
CREATE POLICY "Public read players" ON players FOR SELECT USING (true);
CREATE POLICY "Public read bids" ON round_bids FOR SELECT USING (true);

-- player_hands는 클라이언트 직접 조회 전면 차단 (정책 미생성 = 기본 DENY)
-- 본인 패 조회는 반드시 Edge Function(get-my-hand)에서 session_token 검증 후 반환
-- 라운드 종료 시 전체 패 공개는 Edge Function(call-bluff)이 rooms.last_round_result에 기록하여 전파
