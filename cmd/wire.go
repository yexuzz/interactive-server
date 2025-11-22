//go:build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/yexuzz/interactive/cmd/app"
	"github.com/yexuzz/interactive/grpc"
	"github.com/yexuzz/interactive/internal/events"
	"github.com/yexuzz/interactive/internal/repository"
	"github.com/yexuzz/interactive/internal/repository/cache"
	"github.com/yexuzz/interactive/internal/repository/dao"
	"github.com/yexuzz/interactive/internal/service"
	"github.com/yexuzz/interactive/ioc"
)

var thirdPartySet = wire.NewSet(
	ioc.InitRedis,
	ioc.InitDB,
	ioc.InitLogger,
	ioc.InitKafka,
)

var interactiveSvcProvider = wire.NewSet(
	cache.NewRedisInteractiveCache,
	dao.NewGormInteractiveDao,
	repository.NewCachedInteractiveRepository,
	service.NewInteractiveService,
)

func InitApp() *app.App {
	wire.Build(
		thirdPartySet,
		interactiveSvcProvider,
		events.NewInteractiveReadEventConsumer,
		ioc.NewConsumers,
		grpc.NewInteractiveServiceServer,
		ioc.InitGrpcxServer,
		wire.Struct(new(app.App), "*"),
	)
	return new(app.App)
}
