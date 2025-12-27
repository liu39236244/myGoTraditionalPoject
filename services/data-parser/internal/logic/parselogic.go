package logic

import (
    "context"
    "encoding/json"
    "strings"

    "data-parser/internal/svc"
    "data-parser/internal/types"

    "github.com/zeromicro/go-zero/core/logx"
)

type ParseLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewParseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ParseLogic {
    return &ParseLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *ParseLogic) Parse(req *types.ParseRequest) (resp *types.ParseResponse, err error) {
    var result string
    count := 0

    switch req.DataType {
    case "json":
        var data interface{}
        if err := json.Unmarshal([]byte(req.Data), &data); err == nil {
            result = "JSON parsed successfully"
            count = len(req.Data)
        } else {
            result = "JSON parse error: " + err.Error()
        }
    case "csv":
        lines := strings.Split(req.Data, "\n")
        result = "CSV parsed successfully"
        count = len(lines)
    default:
        result = "Unknown data type"
        count = 0
    }

    return &types.ParseResponse{
        Result: result,
        Count:  count,
    }, nil
}
