package logic

import (
    "context"

    "api-gateway/internal/svc"
    "api-gateway/internal/types"

    "github.com/zeromicro/go-zero/core/logx"
)

type HealthCheckLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewHealthCheckLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HealthCheckLogic {
    return &HealthCheckLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *HealthCheckLogic) HealthCheck(req *types.HealthCheckRequest) (resp *types.HealthCheckResponse, err error) {
    return &types.HealthCheckResponse{
        Status: "ok",
    }, nil
}
