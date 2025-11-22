package wrr

import (
	"context"
	"errors"
	"google.golang.org/grpc/balancer"
	"google.golang.org/grpc/balancer/base"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"sync"
)

// PickerBuilder 基于权重的负载均衡算法
type PickerBuilder struct {
}

func (p *PickerBuilder) Build(info base.PickerBuildInfo) balancer.Picker {
	var conns = make([]*conn, 0, len(info.ReadySCs))
	//sc => SubConn
	//sci => SubConnInfo
	for sc, sci := range info.ReadySCs {
		cc := &conn{
			cc: sc,
		}
		md, ok := sci.Address.Metadata.(map[string]any)
		if ok {
			weightVal, _ := md["weight"].(float64)
			cc.weight = int(weightVal)
		}
		if cc.weight == 0 {
			cc.weight = 10
		}
		cc.currentWeight = cc.weight
		conns = append(conns, cc)
	}
	return &Picker{}
}

// Picker 真正执行负载均衡的地方
type Picker struct {
	conns []*conn
	mutex sync.Mutex
}

// Pick 实现基于权重的负载均衡算法
func (p *Picker) Pick(info balancer.PickInfo) (balancer.PickResult, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if len(p.conns) == 0 {
		//没有候选节点
		return balancer.PickResult{}, balancer.ErrNoSubConnAvailable
	}
	var total int
	var maxCC *conn
	//计算当前权重
	for _, cc := range p.conns {
		if !cc.available {
			continue
		}
		total += cc.weight
		cc.currentWeight = cc.currentWeight + cc.weight
		if maxCC == nil || cc.currentWeight > maxCC.currentWeight {
			maxCC = cc
		}
	}

	//更新
	maxCC.currentWeight = maxCC.currentWeight - total
	//maxCC就是挑选出来的节点
	return balancer.PickResult{
		SubConn: maxCC.cc,
		Done: func(info balancer.DoneInfo) {
			//在这里根据调用结果来调整权重
			err := info.Err
			if err == nil {
				//可以考虑增加权重
				return
			}
			switch {
			case errors.Is(err, context.Canceled):
			case errors.Is(err, context.DeadlineExceeded):
			//超时 可以考虑降低权重
			default:
				st, ok := status.FromError(err)
				if ok {
					code := st.Code()
					switch code {
					case codes.Unavailable:
						//这里可能是熔断
						//需要考虑挪走该节点,已经不可用了
						maxCC.available = false
						go func() {
							//借助 health check 去探活
							if p.healthCheck(maxCC) {
								maxCC.available = true
								//调低当前权重 流量控制
								maxCC.currentWeight = 1
							}
						}()
					case codes.ResourceExhausted:
						//这里可能是限流
						//可以挪走 或者 降低权重 减少被选中的概率
					}
				}
			}
		},
	}, nil
}

func (p *Picker) healthCheck(cc *conn) bool {
	// 调用grpc内置的health check接口
	return true
}

// conn 节点
type conn struct {
	weight        int              //权重
	currentWeight int              //当前权重
	cc            balancer.SubConn //grpc里代表一个节点的表达
	available     bool
}
