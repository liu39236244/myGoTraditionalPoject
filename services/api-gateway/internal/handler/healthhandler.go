package handler

import (
    "net/http"

    "api-gateway/internal/logic"
    "api-gateway/internal/svc"
    "api-gateway/internal/types"

    "github.com/zeromicro/go-zero/rest/httpx"
)

func healthCheckHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var req types.HealthCheckRequest
        if err := httpx.Parse(r, &req); err != nil {
            httpx.ErrorCtx(r.Context(), w, err)
            return
        }

        l := logic.NewHealthCheckLogic(r.Context(), svcCtx)
        resp, err := l.HealthCheck(&req)
        if err != nil {
            httpx.ErrorCtx(r.Context(), w, err)
        } else {
            httpx.OkJsonCtx(r.Context(), w, resp)
        }
    }
}
