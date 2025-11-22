package ioc

import (
	"github.com/spf13/viper"
	"github.com/yexuzz/interactive/pkg/logger"

	"github.com/yexuzz/interactive/grpc"
	"github.com/yexuzz/interactive/pkg/grpcx"
	grpcPkg "google.golang.org/grpc"
)

func InitGrpcxServer(intrSvc *grpc.InteractiveServiceServer, l logger.Logger) *grpcx.Server {
	type Config struct {
		Name      string   `yaml:"name"`
		Port      string   `yaml:"port"`
		EtcdAddrs []string `yaml:"etcdAddrs"`
	}

	var cfg Config
	err := viper.UnmarshalKey("grpc.server", &cfg)
	if err != nil {
		panic(err)
	}

	server := grpcPkg.NewServer()
	intrSvc.Register(server)

	return &grpcx.Server{
		Server:    server,
		Port:      cfg.Port,
		EtcdAddrs: cfg.EtcdAddrs,
		Name:      cfg.Name,
		Logger:    l,
	}
}
