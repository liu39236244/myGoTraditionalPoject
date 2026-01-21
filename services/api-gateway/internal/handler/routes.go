package handler

import (
	"net/http"

	"api-gateway/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	server.AddRoutes(
		[]rest.Route{
			{
				Method:  http.MethodGet,
				Path:    "/health",
				Handler: healthCheckHandler(serverCtx),
			},
		},
	)

	// 添加转发到Gin-Vue-Admin后端的路由
	server.AddRoutes(
		[]rest.Route{
			{
				Method:  http.MethodGet,
				Path:    "/user/*",
				Handler: adminProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodPost,
				Path:    "/user/*",
				Handler: adminProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodPut,
				Path:    "/user/*",
				Handler: adminProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodDelete,
				Path:    "/user/*",
				Handler: adminProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/base/*",
				Handler: adminProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodPost,
				Path:    "/base/*",
				Handler: adminProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodPut,
				Path:    "/base/*",
				Handler: adminProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodDelete,
				Path:    "/base/*",
				Handler: adminProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/system/*",
				Handler: adminProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodPost,
				Path:    "/system/*",
				Handler: adminProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodPut,
				Path:    "/system/*",
				Handler: adminProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodDelete,
				Path:    "/system/*",
				Handler: adminProxyHandler(serverCtx),
			},
		},
	)

	// 添加转发到微服务的路由
	server.AddRoutes(
		[]rest.Route{
			{
				Method:  http.MethodGet,
				Path:    "/parser/*",
				Handler: parserProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodPost,
				Path:    "/parser/*",
				Handler: parserProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodPut,
				Path:    "/parser/*",
				Handler: parserProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodDelete,
				Path:    "/parser/*",
				Handler: parserProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/receiver/*",
				Handler: receiverProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodPost,
				Path:    "/receiver/*",
				Handler: receiverProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodPut,
				Path:    "/receiver/*",
				Handler: receiverProxyHandler(serverCtx),
			},
			{
				Method:  http.MethodDelete,
				Path:    "/receiver/*",
				Handler: receiverProxyHandler(serverCtx),
			},
		},
	)
}
