package server

import (
	"context"
	ssov1 "protos/gen/go/sso"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type serverAPI struct {
	ssov1.UnsafeAuthServer
	auth Auth
}

func Register(grpcServer *grpc.Server, auth Auth) {
	ssov1.RegisterAuthServer(grpcServer, &serverAPI{auth: auth})
}

type Auth interface {
	Login (
		ctx context.Context,
		email string,
		passwrod string,
		appID  int64, 
	) (token string, err error)
	RegisterNewUser (
		ctx context.Context, 
		email string, 
		password string, 
	) (userId int64, err error)
}

func (s *serverAPI) Register(ctx context.Context, in *ssov1.RegisterRequest) (*ssov1.RegisterResponse, error) {
	if in.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if in.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password in required")
	}

	user_id, err := s.auth.RegisterNewUser(ctx, in.Email, in.Password)

	if err != nil {
		return nil, status.Error(codes.Internal, "faild to register")
	}

	return &ssov1.RegisterResponse{UserId: user_id}, nil 

}

func (s *serverAPI) Login (ctx context.Context, in *ssov1.LoginRequest) (*ssov1.LoginResponse, error) {
	if in.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is requred")
	}
	if in.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password in required")
	}
	if in.GetAppId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "app_id is required")
	}
	
	token, err := s.auth.Login(ctx, in.Email, in.Password, in.AppId)

	if err != nil {
		return nil, status.Error(codes.Internal, "faild to login")
	}

	return &ssov1.LoginResponse{Token: token}, nil
}