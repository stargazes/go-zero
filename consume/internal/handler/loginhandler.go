package handler

import (
	"context"
	"encoding/json"

	"agri/consume/internal/svc"
	"agri/rpc/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginMessage struct {
	UserId   int64  `json:"userId"`
	Username string `json:"username"`
	Action   string `json:"action"`
}

type LoginHandler struct {
	svcCtx *svc.ServiceContext
}

func NewLoginHandler(svcCtx *svc.ServiceContext) *LoginHandler {
	return &LoginHandler{
		svcCtx: svcCtx,
	}
}

// Consume 实现消息消费
func (h *LoginHandler) Consume(msg string) error {
	logx.Infof("收到登录消息: %s", msg)

	var loginMsg LoginMessage
	if err := json.Unmarshal([]byte(msg), &loginMsg); err != nil {
		logx.Errorf("解析消息失败: %v", err)
		return err
	}

	// 处理业务逻辑
	logx.Infof("处理用户登录: userId=%d, username=%s, action=%s",
		loginMsg.UserId, loginMsg.Username, loginMsg.Action)

	// 调用 RPC 获取用户信息
	userInfo, err := h.svcCtx.UserRpc.UserInfo(context.Background(), &user.UserInfoReq{
		UserId: int32(loginMsg.UserId),
	})
	if err != nil {
		logx.Errorf("调用 UserRpc.UserInfo 失败: %v", err)
		return err
	}
	logx.Infof("获取到用户信息: username=%s, images=%s", userInfo.Username, userInfo.HeaderImg)

	// 示例：记录到数据库
	// h.svcCtx.DB.Create(&LoginLog{
	//     UserId:   loginMsg.UserId,
	//     Username: loginMsg.Username,
	//     Action:   loginMsg.Action,
	// })

	// 示例：缓存到 Redis
	// cacheKey := fmt.Sprintf("user:last_login:%d", loginMsg.UserId)
	// h.svcCtx.Redis.Setex(cacheKey, loginMsg.Username, 86400)

	return nil
}
