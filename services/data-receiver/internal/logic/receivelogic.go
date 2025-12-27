package logic

import (
    "context"
    "fmt"
    "time"

    "data-receiver/internal/svc"
    "data-receiver/internal/types"

    "github.com/zeromicro/go-zero/core/logx"
)

type ReceiveLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewReceiveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReceiveLogic {
    return &ReceiveLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *ReceiveLogic) Receive(req *types.ReceiveRequest) (resp *types.ReceiveResponse, err error) {
    id := fmt.Sprintf("%d", time.Now().UnixNano())

    l.Infof("Received data from source: %s, ID: %s", req.Source, id)

    return &types.ReceiveResponse{
        Message: "Data received successfully",
        ID:      id,
    }, nil
}
