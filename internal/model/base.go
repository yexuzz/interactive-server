package model

type BaseModel struct {
	ID         int64 `gorm:"column:id;primaryKey;autoIncrement;type:bigint;comment:主键ID"`
	CreateTime int64 `gorm:"column:create_time;not null;comment:创建时间(毫秒)"`
	UpdateTime int64 `gorm:"column:update_time;not null;comment:更新时间(毫秒)"`
}
