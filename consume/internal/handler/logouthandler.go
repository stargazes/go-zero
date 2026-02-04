package handler

import (
	"context"
	"encoding/json"

	"agri/consume/internal/svc"
	"agri/rpc/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type LogoutMessage struct {
	UserId   int64  `json:"userId"`
	Username string `json:"username"`
	Action   string `json:"action"`
}

type LogoutHandler struct {
	svcCtx *svc.ServiceContext
}

func NewLogoutHandler(svcCtx *svc.ServiceContext) *LogoutHandler {
	return &LogoutHandler{
		svcCtx: svcCtx,
	}
}

// Consume 实现消息消费
func (h *LogoutHandler) Consume(msg string) error {
	logx.Infof("收到登出消息: %s", msg)

	var logoutMsg LogoutMessage
	if err := json.Unmarshal([]byte(msg), &logoutMsg); err != nil {
		logx.Errorf("解析消息失败: %v", err)
		return err
	}

	// 处理登出业务逻辑
	logx.Infof("处理用户登出: userId=%d, username=%s", logoutMsg.UserId, logoutMsg.Username)

	// 调用 RPC
	userInfo, err := h.svcCtx.UserRpc.UserInfo(context.Background(), &user.UserInfoReq{
		UserId: int32(logoutMsg.UserId),
	})
	if err != nil {
		logx.Errorf("调用 UserRpc.UserInfo 失败: %v", err)
		return err
	}
	logx.Infof("用户 %s 已登出", userInfo.Username)

	return nil
}
