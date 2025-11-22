package model

const TableNameLike = "like"

type LikeStatus int

const (
	LikeStatusLiked   LikeStatus = 1 //已点赞
	LikeStatusUnLiked LikeStatus = 2 //未点赞
)

type Like struct {
	BaseModel
	UserID string `gorm:"column:user_id;type:varchar(32);uniqueIndex:udx_uid_biz_bid;"` //用户id
	Biz    string `gorm:"column:biz;type:varchar(32);uniqueIndex:udx_uid_biz_bid;"`     //业务标识
	BizID  int64  `gorm:"column:biz_id;uniqueIndex:udx_uid_biz_bid;"`                   //业务id
	Status int
}

func (Like) TableName() string {
	return TableNameLike
}
