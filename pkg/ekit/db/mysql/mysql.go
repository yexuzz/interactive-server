package mysql

import (
	"errors"
	"gorm.io/gorm"
)

func IsGormRecordNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
