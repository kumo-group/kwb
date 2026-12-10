package kwd

import (
	"xygo/addons/kwd/controller"
	"xygo/internal/addon"
	"xygo/internal/middleware"

	// 空导入：触发 queues、crons 子包的 init() 注册
	_ "xygo/addons/kwd/queues"
	_ "xygo/addons/kwd/crons"

	"github.com/gogf/gf/v2/net/ghttp"
)

func init() {
	addon.Register(addon.Module{
		Name:  "kwd",
		Mount: mountRoutes,
	})
}

func mountRoutes(s *ghttp.Server) {
	// 路由组 1：平台管理端 — 复用核心 AdminAuth
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.CORS,
			middleware.ResponseHandler,
		)
		group.Group("/", func(ag *ghttp.RouterGroup) {
			ag.Middleware(middleware.AdminAuth, middleware.DemoGuard, middleware.OperationLog)
			ag.Bind(controller.NewAdminV1())
		})
	})

	// 路由组 2：Addon 自身端 — 独立鉴权
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.CORS,
			middleware.ResponseHandler,
			kwdResolve,
			kwdAuth,
			middleware.DemoGuard,
		)
		group.Bind(controller.NewV1())
	})
}
