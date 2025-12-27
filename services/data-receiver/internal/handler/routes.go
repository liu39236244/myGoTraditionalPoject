package handler

import (
    "net/http"

    "data-receiver/internal/svc"

    "github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
    server.AddRoutes(
        []rest.Route{
            {
                Method:  http.MethodPost,
                Path:    "/receive",
                Handler: receiveHandler(serverCtx),
            },
        },
    )
}
