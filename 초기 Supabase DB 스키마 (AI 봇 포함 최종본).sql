-- Bluff Online 초기 데이터베이스 스키마 및 RLS 보안 정책 (AI 봇 지원 통합본)

-- 1. 게임방 테이블 (전체 공개 동기화 영역)
CREATE TABLE IF NOT EXISTS rooms (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_code VARCHAR(6) UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  host_player_id UUID,
  status VARCHAR(20) NOT NULL DEFAULT 'WAITING' CHECK (status IN ('WAITING', 'PLAYING', 'REVEAL', 'FINISHED')),
  current_round INT NOT NULL DEFAULT 0,
  current_turn_seat INT,
  current_bid JSONB,          -- {"player_id": "uuid", "count": 4, "face": 3} (6은 별/조커)
  last_round_result JSONB,    -- 도전 결과 및 공개된 전체 주사위 스냅샷
  turn_version INT NOT NULL DEFAULT 0, -- 동시/중복 요청 방지용 낙관적 락 버전
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '6 hours')
);

-- 2. 참가자 테이블 (사람 및 AI 봇 통합 관리)
CREATE TABLE IF NOT EXISTS players (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  nickname VARCHAR(20) NOT NULL,
  seat_index INT NOT NULL CHECK (seat_index >= 0 AND seat_index <= 5),
  dice_count INT NOT NULL DEFAULT 5 CHECK (dice_count >= 0 AND dice_count <= 5),
  is_bot BOOLEAN NOT NULL DEFAULT FALSE,       -- AI 봇 여부
  bot_personality VARCHAR(20) DEFAULT 'BALANCED' CHECK (bot_personality IN ('CONSERVATIVE', 'BALANCED', 'AGGRESSIVE')), -- 봇 성향
  is_connected BOOLEAN NOT NULL DEFAULT TRUE,
  session_token_hash TEXT,                     -- 사람은 필수, AI 봇은 NULL 허용
  joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE(room_id, seat_index),
  UNIQUE(room_id, nickname),
  CONSTRAINT check_human_token CHECK (is_bot = TRUE OR session_token_hash IS NOT NULL)
);

-- 3. 개인 주사위 패 테이블 (엄격한 서버 전용 격리 영역 - 봇 주사위도 동일하게 서버만 조회)
CREATE TABLE IF NOT EXISTS player_hands (
  player_id UUID PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  round_number INT NOT NULL,
  dice_values INT[] NOT NULL, -- 예: [1, 4, 6, 6, 2] (6은 별/조커)
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. 라운드 입찰 기록 테이블
CREATE TABLE IF NOT EXISTS round_bids (
  id BIGSERIAL PRIMARY KEY,
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  round_number INT NOT NULL,
  player_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
  bid_count INT NOT NULL,
  bid_face INT NOT NULL CHECK (bid_face >= 1 AND bid_face <= 6),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 인덱스 설정
CREATE INDEX IF NOT EXISTS idx_rooms_code ON rooms(room_code);
CREATE INDEX IF NOT EXISTS idx_players_room ON players(room_id);
CREATE INDEX IF NOT EXISTS idx_round_bids_room_round ON round_bids(room_id, round_number);

-- ==========================================
-- Row Level Security (RLS) 설정
-- ==========================================
ALTER TABLE rooms ENABLE ROW LEVEL SECURITY;
ALTER TABLE players ENABLE ROW LEVEL SECURITY;
ALTER TABLE player_hands ENABLE ROW LEVEL SECURITY;
ALTER TABLE round_bids ENABLE ROW LEVEL SECURITY;

-- 공개 테이블 읽기 허용 (모든 쓰기 작업은 Service Role을 사용하는 Edge Functions에서만 수행)
CREATE POLICY "Allow public read on rooms"
  ON rooms FOR SELECT USING (true);

CREATE POLICY "Allow public read on players"
  ON players FOR SELECT USING (true);

CREATE POLICY "Allow public read on round_bids"
  ON round_bids FOR SELECT USING (true);

-- 비공개 주사위 테이블: 클라이언트 직접 조회 전면 차단 (오직 get-my-hand Edge Function을 통해서만 본인 패 조회 가능)
CREATE POLICY "Deny direct client access on player_hands"
  ON player_hands FOR ALL USING (false);

-- Realtime 구독 활성화 대상 테이블 등록 (player_hands는 절대 등록하지 않음)
ALTER PUBLICATION supabase_realtime ADD TABLE rooms;
ALTER PUBLICATION supabase_realtime ADD TABLE players;
ALTER PUBLICATION supabase_realtime ADD TABLE round_bids;