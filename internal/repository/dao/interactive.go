package dao

import (
	"context"
	"github.com/yexuzz/interactive/internal/model"
	"github.com/yexuzz/interactive/pkg/logger"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

type InteractiveDao interface {
	InsertLike(ctx context.Context, like model.Like) error

	CancelLike(ctx context.Context, biz string, bizID int64, userID string) error

	GetLike(ctx context.Context, biz string, bizID int64, userId string) (model.Like, error)

	IncrReadCount(ctx context.Context, biz string, bizID int64) error
	BatchIncrReadCount(ctx context.Context, biz string, bizIDs []int64) error

	GetInteractive(ctx context.Context, biz string, bizID int64) (model.Interactive, error)
}

type GormInteractiveDao struct {
	db     *gorm.DB
	logger logger.Logger
}

func NewGormInteractiveDao(db *gorm.DB, logger logger.Logger) InteractiveDao {
	return &GormInteractiveDao{
		db:     db,
		logger: logger,
	}
}

// InsertLike 插入点赞记录 并且 增加点赞数
func (dao *GormInteractiveDao) InsertLike(ctx context.Context, like model.Like) error {
	now := time.Now().UnixMilli()
	like.CreateTime = now
	like.UpdateTime = now
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.OnConflict{
			DoUpdates: clause.Assignments(map[string]any{
				"now":    now,
				"status": like.Status,
			}),
		}).Create(&like).Error
		if err != nil {
			return err
		}

		return tx.Clauses(clause.OnConflict{
			DoUpdates: clause.Assignments(map[string]any{
				"like_count":  gorm.Expr("like_count + 1"),
				"update_time": now,
			}),
		}).Create(&model.Interactive{
			Biz:       like.Biz,
			BizID:     like.BizID,
			ReadCount: 1,
			BaseModel: model.BaseModel{
				CreateTime: now,
				UpdateTime: now,
			},
		}).Error
	})
}

// CancelLike 取消点赞 并且 减少点赞数
func (dao *GormInteractiveDao) CancelLike(ctx context.Context, biz string, bizID int64, userID string) error {
	now := time.Now().UnixMilli()
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		//取消点赞
		err := tx.Model(model.Like{}).Where("biz = ? and biz_id = ? and user_id = ?", biz, bizID, userID).Updates(map[string]any{
			"update_time": now,
			"status":      model.LikeStatusUnLiked,
		}).Error
		if err != nil {
			return err
		}
		//减少点赞数量
		return tx.Model(&model.Interactive{}).Where("biz = ? and biz_id = ?", biz, bizID).Updates(map[string]any{
			"update_time": now,
			"like_count":  gorm.Expr("like_count - 1"),
		}).Error
	})
}

func (dao *GormInteractiveDao) IncrReadCount(ctx context.Context, biz string, bizID int64) error {
	now := time.Now().UnixMilli()
	return dao.db.WithContext(ctx).Clauses(clause.OnConflict{
		DoUpdates: clause.Assignments(map[string]any{
			"read_count":  gorm.Expr("read_count + 1"),
			"update_time": now,
		}),
	}).Create(&model.Interactive{
		Biz:       biz,
		BizID:     bizID,
		ReadCount: 1,
		BaseModel: model.BaseModel{
			CreateTime: now,
			UpdateTime: now,
		},
	}).Error
}

func (dao *GormInteractiveDao) BatchIncrReadCount(ctx context.Context, biz string, bizIDs []int64) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txDao := NewGormInteractiveDao(tx, dao.logger)
		for i := range bizIDs {
			err := txDao.IncrReadCount(ctx, biz, bizIDs[i])
			if err != nil {
				dao.logger.Error("增加阅读数失败", logger.String("biz", biz), logger.Int64("bizId", bizIDs[i]), logger.Error(err))
			}
		}
		return nil
	})
}

func (dao *GormInteractiveDao) GetLike(ctx context.Context, biz string, bizID int64, userID string) (model.Like, error) {
	var res model.Like
	err := dao.db.WithContext(ctx).Where("biz = ? and biz_id = ? and user_id = ?", biz, bizID, userID).First(&res).Error
	return res, err
}

func (dao *GormInteractiveDao) GetInteractive(ctx context.Context, biz string, bizID int64) (model.Interactive, error) {
	var res model.Interactive
	err := dao.db.WithContext(ctx).Where("biz = ? and biz_id = ?", biz, bizID).First(&res).Error
	return res, err
}
