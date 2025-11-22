package domain

type LikeStatus int

const (
	LikeStatusLiked   LikeStatus = 1 //已点赞
	LikeStatusUnLiked LikeStatus = 2 //未点赞
)

func (l LikeStatus) Int() int {
	return int(l)
}

type Like struct {
	ID         int64      `json:"id"`
	UserID     string     `json:"userId"` //用户id
	Biz        string     `json:"biz"`    //业务标识
	BizID      int64      `json:"bizID"`  //业务id
	Status     LikeStatus `json:"status"`
	CreateTime int64      `json:"createTime"`
	UpdateTime int64      `json:"updateTime"`
}
