package domain

type Interactive struct {
	ID           int64  `json:"id"`
	Biz          string `json:"biz"`
	BizID        int64  `json:"bizId"`
	ReadCount    int64  `json:"readCount"`
	LikeCount    int64  `json:"likeCount"`
	CollectCount int64  `json:"collectCount"`
	Liked        bool   `json:"liked"`
	Collected    bool   `json:"collected"`

	CreateTime int64 `json:"createTime"`
	UpdateTime int64 `json:"updateTime"`
}
