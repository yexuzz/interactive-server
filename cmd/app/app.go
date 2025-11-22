package app

import (
	"github.com/yexuzz/interactive/pkg/grpcx"
	"github.com/yexuzz/interactive/pkg/saramax"
)

// 为了控制生命周期
type App struct {
	Server    *grpcx.Server
	Consumers []saramax.Consumer
}
