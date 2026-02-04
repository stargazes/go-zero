// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"agri/rpc/user/user"
	"context"

	"agri/api/user/internal/svc"
	"agri/api/user/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type InfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfoLogic {
	return &InfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *InfoLogic) Info(req *types.InfoReq) (resp *types.InfoResp, err error) {
	// 记录请求日志
	l.Infof("查询用户信息, userId: %d", req.Id)

	// 从 context 获取当前登录用户
	currentUserId := l.ctx.Value("userId")
	if currentUserId != nil {
		l.Infof("当前登录用户: %v", currentUserId)
		l.Infof("当前登录用户名: %v", l.ctx.Value("username"))
	}

	// 调用 RPC 查询用户信息
	info, err := l.svcCtx.UserRpc.UserInfo(l.ctx, &user.UserInfoReq{
		UserId: int32(req.Id),
	})
	if err != nil {
		l.Errorf("查询用户信息失败, userId: %d, error: %v", req.Id, err)
		return nil, err
	}

	l.Infof("查询用户信息成功, username: %s", info.Username)

	resp = &types.InfoResp{
		Username:  info.Username,
		NickName:  info.Nickname,
		HeaderImg: info.HeaderImg,
	}
	return
}
