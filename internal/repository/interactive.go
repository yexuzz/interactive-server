package repository

import (
	"context"
	"errors"
	"github.com/yexuzz/interactive/internal/domain"
	"github.com/yexuzz/interactive/internal/model"
	"github.com/yexuzz/interactive/pkg/logger"
	"gorm.io/gorm"

	"github.com/yexuzz/interactive/internal/repository/cache"
	"github.com/yexuzz/interactive/internal/repository/dao"
)

type InteractiveRepository interface {
	IncrLike(ctx context.Context, biz string, bizID int64, userID string) error
	DecrLike(ctx context.Context, biz string, bizID int64, userID string) error
	IncrReadCount(ctx context.Context, biz string, bizID int64) error
	BatchIncrReadCount(ctx context.Context, biz string, bizIDs []int64) error

	GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error)

	Liked(ctx context.Context, biz string, bizID int64, userID string) (bool, error)
}

type CachedInteractiveRepository struct {
	interactiveDao   dao.InteractiveDao
	interactiveCache cache.InteractiveCache
	logger           logger.Logger
}

func NewCachedInteractiveRepository(
	interactiveDao dao.InteractiveDao,
	interactiveCache cache.InteractiveCache,
	logger logger.Logger,
) InteractiveRepository {
	return &CachedInteractiveRepository{
		interactiveDao:   interactiveDao,
		interactiveCache: interactiveCache,
		logger:           logger,
	}
}

// IncrLike 点赞
func (repo *CachedInteractiveRepository) IncrLike(ctx context.Context, biz string, bizID int64, userID string) error {
	if err := repo.interactiveDao.InsertLike(ctx, model.Like{
		Biz:    biz,
		BizID:  bizID,
		UserID: userID,
		Status: domain.LikeStatusLiked.Int(),
	}); err != nil {
		return err
	}
	return repo.interactiveCache.IncrLikeCountIfPresent(ctx, biz, bizID)
}

// DecrLike 取消点赞
func (repo *CachedInteractiveRepository) DecrLike(ctx context.Context, biz string, bizID int64, userID string) error {
	if err := repo.interactiveDao.CancelLike(ctx, biz, bizID, userID); err != nil {
		return err
	}
	return repo.interactiveCache.DecrLikeCountIfPresent(ctx, biz, bizID)
}

// IncrReadCount 增加阅读数
func (repo *CachedInteractiveRepository) IncrReadCount(ctx context.Context, biz string, bizID int64) error {
	err := repo.interactiveDao.IncrReadCount(ctx, biz, bizID)
	if err != nil {
		return err
	}

	go func() {
		err = repo.interactiveCache.IncrReadCountIfPresent(ctx, biz, bizID)
		if err != nil {
			repo.logger.Error("缓存记录阅读数失败", logger.Error(err))
		}
	}()
	return nil
}

// BatchIncrReadCount 批量增加阅读事件
func (repo *CachedInteractiveRepository) BatchIncrReadCount(ctx context.Context, biz string, bizIDs []int64) error {
	return repo.interactiveDao.BatchIncrReadCount(ctx, biz, bizIDs)
}

func (repo *CachedInteractiveRepository) GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error) {
	intr, err := repo.interactiveCache.GetInteractive(ctx, biz, bizID)
	if err == nil {
		return intr, nil
	}
	daoIntr, err := repo.interactiveDao.GetInteractive(ctx, biz, bizID)
	if err != nil {
		return domain.Interactive{}, err
	}
	intr = repo.toIntrDomain(daoIntr)

	err = repo.interactiveCache.SetInteractive(ctx, intr)
	if err != nil {
		repo.logger.Error("回写interactive到缓存失败", logger.Error(err))
	}
	return intr, nil
}

func (repo *CachedInteractiveRepository) Liked(ctx context.Context, biz string, bizID int64, userID string) (bool, error) {
	like, err := repo.interactiveDao.GetLike(ctx, biz, bizID, userID)
	switch {
	case err == nil:
		if like.Status == domain.LikeStatusLiked.Int() {
			return true, nil
		}
		return false, nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return false, nil
	default:
		return false, err
	}
}

func (repo *CachedInteractiveRepository) toIntrEntity(interactive domain.Interactive) model.Interactive {
	return model.Interactive{}
}
func (repo *CachedInteractiveRepository) toIntrDomain(interactive model.Interactive) domain.Interactive {
	return domain.Interactive{}
}
