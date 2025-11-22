package interactive

import (
	"context"
	"github.com/stretchr/testify/require"
	intrv1 "github.com/yexuzz/coinhub-api/proto/gen/interactive/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"testing"
)

func TestGrpcClient(t *testing.T) {
	cc, err := grpc.Dial("localhost:8090",
		grpc.WithTransportCredentials(insecure.NewCredentials()), // << 必须加
	)
	require.NoError(t, err)
	client := intrv1.NewInteractiveServiceClient(cc)
	resp, err := client.GetInteractive(context.Background(), &intrv1.GetInteractiveRequest{
		Biz:    "",
		BizId:  1,
		UserId: 1,
	})
	require.NoError(t, err)
	t.Log(resp)
}
