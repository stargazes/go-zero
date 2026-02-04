package logic

import (
	"agri/rpc/user/internal/model"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"strings"

	"agri/rpc/user/internal/svc"
	"agri/rpc/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserLoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserLoginLogic {
	return &UserLoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UserLoginLogic) UserLogin(in *user.UserLoginReq) (*user.UserLoginResp, error) {
	// todo: add your logic here and delete this line
	var userModel model.User
	// 重要：使用 WithContext 传递 context，这样 trace 信息才能传递到 gorm
	err := l.svcCtx.DB.WithContext(l.ctx).Where("username = ?", in.Username).First(&userModel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("用户名不存在！")
			return nil, err
		}
		return nil, err
	}
	hash := md5.Sum([]byte(in.Password))
	hashStr := hex.EncodeToString(hash[:])
	if strings.ToLower(hashStr) != userModel.Password {
		err = errors.New("用户密码有误！")
		return nil, err
	}

	cacheKey := fmt.Sprintf("user:info:%d", userModel.ID)
	err = l.svcCtx.Redis.Setex(cacheKey, userModel.Username, 3600) // 缓存 1 小时
	if err != nil {
		l.Errorf("缓存用户信息失败: %v", err)
	}

	jsonByte, _ := json.Marshal(map[string]interface{}{
		"userId":   userModel.ID,
		"username": userModel.Username,
		"action":   "login",
	})
	//异步记录登录
	err = l.svcCtx.MqSender.Send("user.exchange", "user.login", jsonByte)
	if err != nil {
		return nil, err
	}

	return &user.UserLoginResp{
		UserId:   userModel.ID,
		UserName: userModel.Username,
	}, nil
}
