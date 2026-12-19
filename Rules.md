# Bluff (일반판) 공식 판정 규칙 명세 (확정본)

- **대상:** 보드게임 블러프(Bluff / Liar's Dice) 일반판 (주황색 더블 주사위 기념판 제외)
- **적용 범위:** 서버 측 Edge Function 판정 엔진(`place-bid`, `call-bluff`, `start-round`) 및 프런트엔드 입력 검증 기준

## 1. 구성 및 주사위 눈
- **참가 인원:** 2~6명 (사람 + AI 봇 혼합 가능)
- **초기 주사위:** 생존 플레이어당 일반 주사위 5개
- **주사위 면 매핑:**
  - `1`, `2`, `3`, `4`, `5`: 일반 숫자
  - `6`: 별(`★`, 조커)

## 2. 조커(`★`) 합산 규칙
- 모든 입찰 판정에서 `★`(6)는 현재 호명된 숫자(`face`)와 동일한 값으로 취급한다.
- 테이블 전체의 해당 눈 개수는 **(모든 생존 플레이어의 `face` 일치 개수) + (모든 생존 플레이어의 `6` 개수)**로 계산한다.
- 단, 입찰 대상 `face` 자체가 `6`인 경우에는 `6`의 총개수만 집계한다.

## 3. 입찰(Bid) 유효 조건
이전 입찰이 `(prevCount, prevFace)`일 때, 새 입찰 `(count, face)`는 아래 중 하나를 만족해야 한다.

- **첫 입찰(라운드 시작 시):** `count >= 1`, `1 <= face <= 6`
- **일반 숫자 $\rightarrow$ 일반 숫자 (`prevFace in 1..5`, `face in 1..5`):**
  - `count > prevCount`, 또는 (`count == prevCount` 그리고 `face > prevFace`)
- **일반 숫자 $\rightarrow$ 조커 (`prevFace in 1..5`, `face == 6`):**
  - `count >= ceil(prevCount / 2)`
- **조커 $\rightarrow$ 일반 숫자 (`prevFace == 6`, `face in 1..5`):**
  - `count >= prevCount * 2 + 1`
- **조커 $\rightarrow$ 조커 (`prevFace == 6`, `face == 6`):**
  - `count > prevCount`

턴 순서는 시계 방향(`seat_index` 오름차순 순환, `dice_count > 0`인 생존자만 포함)으로 진행한다.

## 4. 도전("블러프!" 선언) 및 판정
직전 입찰 `(prevCount, prevFace)`에 대해 현재 턴 플레이어가 도전을 선언하면 모든 생존 플레이어의 주사위를 공개하고 `actualCount`를 집계한다.

- **거짓 입찰 적중 (`actualCount < prevCount`):**
  - 입찰자 패배, 차감 수량 = `prevCount - actualCount`
- **과소 입찰 적발 (`actualCount > prevCount`):**
  - 도전자 패배, 차감 수량 = `actualCount - prevCount`
- **정확히 일치 (`actualCount == prevCount`):**
  - 도전자 패배, 차감 수량 = `1`

주사위 차감은 `max(0, dice_count - penalty)`로 반영한다.

## 5. 라운드 전환 및 승리 조건
- 라운드 패배자의 `dice_count`가 1 이상이면 다음 라운드 선(첫 입찰자)이 된다.
- 라운드 패배자가 탈락(`dice_count == 0`)한 경우, 패배자 좌석 기준 시계 방향 첫 번째 생존자가 다음 라운드 선이 된다.
- 생존자(`dice_count > 0`)가 1명만 남으면 즉시 게임을 종료하고 해당 플레이어를 최종 승자로 확정한다.
