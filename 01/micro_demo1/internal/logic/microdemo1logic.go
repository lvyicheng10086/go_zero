package logic

import (
	"context"

	"micro_demo1/internal/svc"
	"micro_demo1/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type Micro_demo1Logic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMicro_demo1Logic(ctx context.Context, svcCtx *svc.ServiceContext) *Micro_demo1Logic {
	return &Micro_demo1Logic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 业务代码逻辑
// 定义入参模型types.Request
// 定义出参模型types.Response
func (l *Micro_demo1Logic) Micro_demo1(req *types.Request) (resp *types.Response, err error) {
	// *types.Request
	resp = &types.Response{
		Message: "hello " + req.Name,
	}
	return resp, nil
}
