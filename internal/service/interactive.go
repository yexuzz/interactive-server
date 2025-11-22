package service

import (
	"context"
	"github.com/yexuzz/interactive/internal/domain"

	"github.com/yexuzz/interactive/internal/repository"
)

type InteractiveService interface {
	IncrReadCnt(ctx context.Context, biz string, bizID int64) error
	Like(ctx context.Context, biz string, bizID int64, userID string) error
	CancelLike(ctx context.Context, biz string, bizID int64, userID string) error

	GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error)

	GetInteractiveByIDs(ctx context.Context, biz string, ids []int64) (map[int64]domain.Interactive, error)
}
type interactiveService struct {
	interactiveRepo repository.InteractiveRepository
}

func NewInteractiveService(interactiveRepo repository.InteractiveRepository) InteractiveService {
	return &interactiveService{
		interactiveRepo: interactiveRepo,
	}
}

func (svc *interactiveService) IncrReadCnt(ctx context.Context, biz string, bizID int64) error {
	//TODO implement me
	panic("implement me")
}

func (svc *interactiveService) GetInteractiveByIDs(ctx context.Context, biz string, ids []int64) (map[int64]domain.Interactive, error) {
	//TODO implement me
	panic("implement me")
}

func (svc *interactiveService) GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error) {
	intr, err := svc.interactiveRepo.GetInteractive(ctx, biz, bizID)
	return intr, err
}

// Like 点赞
func (svc *interactiveService) Like(ctx context.Context, biz string, bizID int64, userID string) error {
	return svc.interactiveRepo.IncrLike(ctx, biz, bizID, userID)
}

// CancelLike 取消点赞
func (svc *interactiveService) CancelLike(ctx context.Context, biz string, bizID int64, userID string) error {
	return svc.interactiveRepo.DecrLike(ctx, biz, bizID, userID)
}

// IncrReadCount 增加阅读数
func (svc *interactiveService) IncrReadCount(ctx context.Context, biz string, bizID int64) error {
	return svc.interactiveRepo.IncrReadCount(ctx, biz, bizID)
}
