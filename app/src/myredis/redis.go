package myredis

// Scan 호출마다 토큰 버킷 rate limiter로 속도를 제한하고
// 토큰 터킷 => 양동이 안에 토큰을 넣는다는 뜻으로 일정한 시간마다 양동이에 제어용 토큰이 생성되고
// 요청이 들어오면 양동이에 토큰이 있는지 확인하고 응답받는 방식
// ex => 100개 양동이에 토큰이 쌓이고 => 100개 요청을 한번에 처리할 수 있게 된다.
// 동시다발적으로 요청을 하게되면 Dos공격으로 인해 서버 과부하로 트래픽에 문제가 생긴다.
// count로 상한두어 Redis 싱글 스레드 점유를 줄인다.
import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

type ScanConfig struct {
	Pattern       string        // session:* (불필요한 와일드카드 지양)
	Count         int64         // 한 번의 SCAN 크기 (보통 100~1000)
	CallPerSec    float64       // 초당 Scan 요청 상한 (20)
	Burst         int           // 순간 허용 버스트 (보통 1~5)
	StepTimeout   time.Duration // 개별 SCAN 호출 타임아웃
	MaxEmptySteps int           // 빈 결과만 연속으로 나올때 조기 중단 기준
}

func ScanKeysSafely(
	ctx context.Context,
	rdb redis.UniversalClient,
	cfg ScanConfig,
	onKey func(ctx context.Context, key string) error,
) error {
	// Example : key 5만개 , 점거창1분 = 60초 , Count = 1000)
	if cfg.Count <= 0 {
		cfg.Count = 1000
	}
	if cfg.CallPerSec <= 0 {
		// callPersec (전체키수/Count) * 1.5
		// 1초당 50~75회 채워짐
		cfg.CallPerSec = 50
	}
	if cfg.Burst <= 0 {
		// cfg.Burst (버킷 용량)
		// 한번에 쌓아둘 수 있는 최대 토큰 (기본값 1)
		cfg.Burst = 1
	}
	if cfg.StepTimeout <= 0 {
		// Scan 호출이 지연,블로킹 때문에 길어질때 무한 대기를 끊는 안전장치
		cfg.StepTimeout = 2 * time.Second
	}
	if cfg.MaxEmptySteps <= 0 {
		// 1000 비정상 커서 루프/병목만 걸러내려는 한계치
		cfg.MaxEmptySteps = 1000
	}
	// 버킷 알고리즘
	limiter := rate.NewLimiter(rate.Limit(cfg.CallPerSec), cfg.Burst)
	// 커서 (초기값 0)
	var cursor uint64
	// 새 데이터를 못찾거나 SCAN이 유의미한 항목을 반환하지 않는 연속 횟수 (조기 종료)
	emptySteps := 0
	for {
		// 1. SCAN 호출 속도 제어 (Redis 부하 / 네트워크 포화 방지)
		if err := limiter.Wait(ctx); err != nil {
			return fmt.Errorf("rate limiter aborted : %w", err)
		}
		stepCtx, cancel := context.WithTimeout(ctx, cfg.StepTimeout)
		keys, nextCursor, err := rdb.Scan(stepCtx, cursor, cfg.Pattern, cfg.Count).Result()
		cancel()
		if err != nil {
			return fmt.Errorf("redis scan failed (cursor=%d)", cursor, err)
		}
		if len(keys) == 0 {
			emptySteps++
			if nextCursor == cursor {
				break
			}
		} else {
			emptySteps = 0
		}
		for _, key := range keys {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := onKey(ctx, key); err != nil {
				return err
			}
		}
		cursor = nextCursor
		if emptySteps >= cfg.MaxEmptySteps || cursor == 0 {
			break
		}
	}
	return nil
}
