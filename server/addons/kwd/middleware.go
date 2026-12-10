package kwd

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	"xygo/internal/consts"
	"xygo/internal/library/contexts"
	"xygo/internal/library/token"
)

// kwdResolve 识别中间件（从请求中解析上下文信息并注入 context）
func kwdResolve(r *ghttp.Request) {
	// TODO: 根据业务需求从请求头/域名/token 中解析上下文
	r.Middleware.Next()
}

// kwdAuth 鉴权中间件
func kwdAuth(r *ghttp.Request) {
	customCtx := &contexts.Context{Module: "kwd"}
	contexts.Init(r, customCtx)

	// 跳过登录接口
	path := r.URL.Path
	if path == "/kwd/auth/login" {
		r.Middleware.Next()
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		r.SetError(gerror.NewCode(consts.CodeNotAuthorized, "未登录"))
		return
	}

	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenStr == "" {
		r.SetError(gerror.NewCode(consts.CodeNotAuthorized, "未登录"))
		return
	}

	// TODO: 使用 token.Endpoint 解析令牌并注入用户信息到 context
	_ = token.ErrTokenKicked // 示例：可处理踢出场景
	_ = tokenStr

	r.Middleware.Next()
}
