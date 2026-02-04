package logic

import (
	"agri/rpc/user/internal/model"
	"context"
	"fmt"

	"agri/rpc/user/internal/svc"
	"agri/rpc/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserInfoLogic {
	return &UserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UserInfoLogic) UserInfo(in *user.UserInfoReq) (*user.UserInfoResp, error) {

	l.Infof("开始查询用户信息, userId: %d", in.UserId)

	var userModel model.User
	cacheKey := fmt.Sprintf("user:info:%d", in.UserId)
	val, err1 := l.svcCtx.Redis.Get(cacheKey) //获取缓存
	if err1 != nil {
		l.Errorf("获取缓存失败: %v", err1)
	}
	l.Infof("缓存的值为：%s", val)

	err := l.svcCtx.DB.WithContext(l.ctx).
		Where("id = ?", in.UserId).
		First(&userModel).Error

	if err != nil {
		return nil, err
	}

	return &user.UserInfoResp{
		Username:  userModel.Username,
		Nickname:  userModel.NickName,
		HeaderImg: userModel.HeaderImg,
	}, nil
}
