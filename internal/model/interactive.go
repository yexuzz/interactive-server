package model

type Interactive struct {
	BaseModel
	Biz          string `gorm:"column:biz;type:varchar(32);uniqueIndex:udx_biz_bid;"`
	BizID        int64  `gorm:"column:biz_id;uniqueIndex:udx_biz_bid;"`
	ReadCount    int64  `gorm:"column:read_count;"`
	LikeCount    int64  `gorm:"column:like_count;"`
	CollectCount int64  `gorm:"column:collect_count;"`
}

func (Interactive) TableName() string {
	return "interactive"
}
