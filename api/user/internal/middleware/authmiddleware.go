package middleware

import (
	"net/http"
)

type AuthMiddleware struct {
}

func NewAuthMiddleware() *AuthMiddleware {
	return &AuthMiddleware{}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 这里可以添加自定义逻辑
		// 比如：检查用户是否被禁用、记录访问日志等
		
		// 调用下一个处理器
		next(w, r)
	}
}
