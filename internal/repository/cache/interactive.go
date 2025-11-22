package cache

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/yexuzz/interactive/internal/domain"
	"strconv"
	"time"
)

const (
	filedLikeCount    = "like_count"
	filedReadCount    = "read_count"
	filedCollectCount = "collect_count"
)

//go:embed lua/interactive_incr_cnt.lua
var luaIncrCount string

type InteractiveCache interface {
	IncrLikeCountIfPresent(ctx context.Context, biz string, bizID int64) error
	DecrLikeCountIfPresent(ctx context.Context, biz string, bizID int64) error
	IncrReadCountIfPresent(ctx context.Context, biz string, bizID int64) error

	SetInteractive(ctx context.Context, interactive domain.Interactive) error
	GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error)
}

type RedisInteractiveCache struct {
	cmd        redis.Cmdable
	expiration time.Duration
}

func NewRedisInteractiveCache() InteractiveCache {
	return &RedisInteractiveCache{}
}

func (cache *RedisInteractiveCache) IncrLikeCountIfPresent(ctx context.Context, biz string, bizID int64) error {
	return cache.cmd.Eval(ctx, luaIncrCount,
		[]string{cache.key(biz, bizID)},
		filedLikeCount, 1).Err()
}

func (cache *RedisInteractiveCache) DecrLikeCountIfPresent(ctx context.Context, biz string, bizID int64) error {
	return cache.cmd.Eval(ctx, luaIncrCount,
		[]string{cache.key(biz, bizID)},
		filedLikeCount, -1).Err()
}

func (cache *RedisInteractiveCache) IncrReadCountIfPresent(ctx context.Context, biz string, bizID int64) error {
	return cache.cmd.Eval(ctx, luaIncrCount,
		[]string{cache.key(biz, bizID)},
		filedReadCount, 1).Err()
}

func (cache *RedisInteractiveCache) SetInteractive(ctx context.Context, interactive domain.Interactive) error {
	bytes, err := json.Marshal(interactive)
	if err != nil {
		return err
	}
	return cache.cmd.Set(ctx, cache.key(interactive.Biz, interactive.BizID), bytes, cache.expiration).Err()
}

func (cache *RedisInteractiveCache) GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error) {
	data, err := cache.cmd.HGetAll(ctx, cache.key(biz, bizID)).Result()
	if err != nil {
		return domain.Interactive{}, err
	}
	if len(data) == 0 {
		return domain.Interactive{}, errors.New("key not found")
	}
	likeCnt, _ := strconv.ParseInt(data[filedLikeCount], 10, 64)
	readCnt, _ := strconv.ParseInt(data[filedReadCount], 10, 64)
	return domain.Interactive{
		LikeCount: likeCnt,
		ReadCount: readCnt,
	}, nil
}

func (cache *RedisInteractiveCache) key(biz string, bizID int64) string {
	return fmt.Sprintf("interactive:%s:%d", biz, bizID)
}
