package logic

import (
	"agri/rpc/user/user"
	"context"
	"time"

	"agri/api/user/internal/svc"
	"agri/api/user/internal/types"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	// 调用 RPC 验证用户名密码
	rpcResp, err := l.svcCtx.UserRpc.UserLogin(l.ctx, &user.UserLoginReq{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}

	// 生成 JWT token
	now := time.Now().Unix()
	accessExpire := l.svcCtx.Config.Auth.AccessExpire

	token, err := l.generateToken(rpcResp.UserId, rpcResp.UserName, now, accessExpire)
	if err != nil {
		return nil, err
	}

	return &types.LoginResp{
		Id:       rpcResp.UserId,
		Name:     rpcResp.UserName,
		Token:    token,
		ExpireAt: now + accessExpire,
	}, nil
}

func (l *LoginLogic) generateToken(userId int64, username string, iat, seconds int64) (string, error) {
	claims := make(jwt.MapClaims)
	claims["exp"] = iat + seconds
	claims["iat"] = iat
	claims["userId"] = userId
	claims["username"] = username

	token := jwt.New(jwt.SigningMethodHS256)
	token.Claims = claims

	return token.SignedString([]byte(l.svcCtx.Config.Auth.AccessSecret))
}
