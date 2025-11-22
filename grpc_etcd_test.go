package interactive

import (
	"context"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	intrv1 "github.com/yexuzz/coinhub-api/proto/gen/interactive/v1"
	intr "github.com/yexuzz/interactive/grpc"
	etcdv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/naming/endpoints"
	"go.etcd.io/etcd/client/v3/naming/resolver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"net"
	"testing"
	"time"
)

type Server struct {
}

type EtcdTestSuite struct {
	suite.Suite
	client *etcdv3.Client
}

func (s *EtcdTestSuite) SetupSuite() {

	client, err := etcdv3.New(etcdv3.Config{
		Endpoints: []string{"localhost:2379"},
	})
	require.NoError(s.T(), err)
	s.client = client
}
func (s *EtcdTestSuite) TestClient() {
	bd, err := resolver.NewBuilder(s.client)
	require.NoError(s.T(), err)
	cc, err := grpc.Dial("etcd:///service/user",
		grpc.WithResolvers(bd),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(s.T(), err)
	client := intrv1.NewInteractiveServiceClient(cc)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	resp, err := client.Like(ctx, &intrv1.LikeRequest{
		Biz:    "post",
		BizId:  1,
		UserId: "1",
	})
	require.NoError(s.T(), err)
	s.T().Log(resp)
}

func (s *EtcdTestSuite) TestServer() {

	//endpoint 以服务为维度 一个服务一个Manger
	em, err := endpoints.NewManager(s.client, "service/user")
	require.NoError(s.T(), err)
	//key是指这个实例的 key
	//如果有instance id 用instance id,如果没有就本机IP+端口
	addr := "127.0.0.1:8090"
	key := "service/user/" + addr

	//这个ctx是控制创建租约的超时
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	var ttl int64 = 30
	leaseResp, err := s.client.Grant(ctx, ttl)
	require.NoError(s.T(), err)

	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err = em.AddEndpoint(ctx, key, endpoints.Endpoint{
		Addr: addr,
	}, etcdv3.WithLease(leaseResp.ID))
	require.NoError(s.T(), err)

	kaCtx, kaCancel := context.WithCancel(context.Background())
	go func() {
		ch, err1 := s.client.KeepAlive(kaCtx, leaseResp.ID)
		require.NoError(s.T(), err1)
		for kaResp := range ch {
			s.T().Log(kaResp)
		}
	}()

	l, err := net.Listen("tcp", ":8090")
	require.NoError(s.T(), err)
	server := grpc.NewServer()
	intrv1.RegisterInteractiveServiceServer(server, &intr.InteractiveServiceServer{})
	err = server.Serve(l)
	s.T().Log(err)
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	kaCancel()
	err = em.DeleteEndpoint(ctx, key)
	server.GracefulStop()
}

func TestEtcd(t *testing.T) {
	suite.Run(t, new(EtcdTestSuite))
}
