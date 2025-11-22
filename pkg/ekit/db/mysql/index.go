package mysql

import (
	"errors"
	"github.com/go-sql-driver/mysql"
	"regexp"
)

// IsUniqueIndexDuplicate 判断是否唯一索引冲突
func IsUniqueIndexDuplicate(err error) bool {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		const uniqueConflictsErrNo uint16 = 1062
		if mysqlErr.Number == uniqueConflictsErrNo {
			return true
		}
	}
	return false
}

// UniqueIndexField 找出唯一索引冲突的列
func UniqueIndexField(err error) string {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		re := regexp.MustCompile(`for key '(.+)'`)
		match := re.FindStringSubmatch(mysqlErr.Message)
		if len(match) > 1 {
			return match[1]
		}
	}
	return ""
}
