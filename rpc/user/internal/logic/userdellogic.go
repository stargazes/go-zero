package logic

import (
	"context"

	"agri/rpc/user/internal/svc"
	"agri/rpc/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserDelLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserDelLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserDelLogic {
	return &UserDelLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UserDelLogic) UserDel(in *user.UserDeleteReq) (*user.UserDeleteResp, error) {
	// todo: add your logic here and delete this line

	return &user.UserDeleteResp{}, nil
}
