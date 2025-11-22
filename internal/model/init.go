package model

import "gorm.io/gorm"

func InitTable(db *gorm.DB) error {
	models := []interface{}{
		Interactive{},
		Like{},
	}

	for _, m := range models {
		// 判断表是否存在
		if !db.Migrator().HasTable(m) {
			if err := db.Migrator().CreateTable(m); err != nil {
				return err
			}
		}
	}

	return nil
}
