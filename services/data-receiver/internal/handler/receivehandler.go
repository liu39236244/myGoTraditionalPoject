package handler

import (
    "net/http"

    "data-receiver/internal/logic"
    "data-receiver/internal/svc"
    "data-receiver/internal/types"

    "github.com/zeromicro/go-zero/rest/httpx"
)

func receiveHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var req types.ReceiveRequest
        if err := httpx.Parse(r, &req); err != nil {
            httpx.ErrorCtx(r.Context(), w, err)
            return
        }

        l := logic.NewReceiveLogic(r.Context(), svcCtx)
        resp, err := l.Receive(&req)
        if err != nil {
            httpx.ErrorCtx(r.Context(), w, err)
        } else {
            httpx.OkJsonCtx(r.Context(), w, resp)
        }
    }
}
