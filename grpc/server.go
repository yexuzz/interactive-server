package grpc

import (
	"context"
	intrv1 "github.com/yexuzz/coinhub-api/proto/gen/interactive/v1"
	"github.com/yexuzz/interactive/internal/domain"
	"github.com/yexuzz/interactive/internal/service"
	"google.golang.org/grpc"
)

// InteractiveServiceServer 把service包装成grpc
type InteractiveServiceServer struct {
	intrv1.UnimplementedInteractiveServiceServer
	svc service.InteractiveService
}

func NewInteractiveServiceServer(svc service.InteractiveService) *InteractiveServiceServer {
	return &InteractiveServiceServer{
		svc: svc,
	}
}

func (s *InteractiveServiceServer) Register(server *grpc.Server) {
	intrv1.RegisterInteractiveServiceServer(server, s)
}

func (s *InteractiveServiceServer) IncrReadCnt(ctx context.Context, request *intrv1.IncrReadCntRequest) (*intrv1.IncrReadCntResponse, error) {
	err := s.svc.IncrReadCnt(ctx, request.Biz, request.GetBizId())
	return &intrv1.IncrReadCntResponse{}, err
}

func (s *InteractiveServiceServer) Like(ctx context.Context, request *intrv1.LikeRequest) (*intrv1.LikeResponse, error) {
	err := s.svc.Like(ctx, request.Biz, request.BizId, request.UserId)
	return &intrv1.LikeResponse{}, err
}

func (s *InteractiveServiceServer) CancelLike(ctx context.Context, request *intrv1.CancelLikeRequest) (*intrv1.CancelLikeResponse, error) {
	err := s.svc.CancelLike(ctx, request.Biz, request.BizId, request.UserId)
	return &intrv1.CancelLikeResponse{}, err
}

func (s *InteractiveServiceServer) Collect(ctx context.Context, request *intrv1.CollectRequest) (*intrv1.CollectResponse, error) {
	//TODO implement me
	panic("implement me")
}

func (s *InteractiveServiceServer) GetInteractive(ctx context.Context, request *intrv1.GetInteractiveRequest) (*intrv1.GetInteractiveResponse, error) {
	intr, err := s.svc.GetInteractive(ctx, request.Biz, request.BizId)
	if err != nil {
		return nil, err
	}
	return &intrv1.GetInteractiveResponse{
		Interactive: s.toDto(intr),
	}, err
}

func (s *InteractiveServiceServer) GetInteractiveByIDs(ctx context.Context, request *intrv1.GetInteractiveByIDsRequest) (*intrv1.GetInteractiveByIDsResponse, error) {
	intrs, err := s.svc.GetInteractiveByIDs(ctx, request.Biz, request.Ids)
	if err != nil {
		return nil, err
	}
	res := make(map[int64]*intrv1.Interactive, len(intrs))
	for k, v := range intrs {
		res[k] = s.toDto(v)
	}
	return &intrv1.GetInteractiveByIDsResponse{
		Interactives: res,
	}, err
}

func (s *InteractiveServiceServer) toDto(intr domain.Interactive) *intrv1.Interactive {
	return &intrv1.Interactive{
		Biz:          intr.Biz,
		BizId:        intr.BizID,
		ReadCount:    intr.ReadCount,
		LikeCount:    intr.LikeCount,
		CollectCount: intr.CollectCount,
		Liked:        intr.Liked,
		Collected:    intr.Collected,
	}
}
