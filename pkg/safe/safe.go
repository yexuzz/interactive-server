package safe

import (
	"github.com/yexuzz/interactive/pkg/logger"
	"runtime/debug"
)

func Go(l logger.Logger, fn func()) {
	go func() {
		defer func() {
			r := recover()
			if r != nil {
				l.Error("Safe()发生panic", logger.Any("err", r), logger.String("stack", string(debug.Stack())))
			}
		}()
		fn()
	}()
}
