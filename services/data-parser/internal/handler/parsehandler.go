package handler

import (
    "net/http"

    "data-parser/internal/logic"
    "data-parser/internal/svc"
    "data-parser/internal/types"

    "github.com/zeromicro/go-zero/rest/httpx"
)

func parseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var req types.ParseRequest
        if err := httpx.Parse(r, &req); err != nil {
            httpx.ErrorCtx(r.Context(), w, err)
            return
        }

        l := logic.NewParseLogic(r.Context(), svcCtx)
        resp, err := l.Parse(&req)
        if err != nil {
            httpx.ErrorCtx(r.Context(), w, err)
        } else {
            httpx.OkJsonCtx(r.Context(), w, resp)
        }
    }
}
