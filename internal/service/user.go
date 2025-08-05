package service

import (
	"context"
	"net/http"
	v1 "realworld-gokratos/api/realworld/v1"
	"realworld-gokratos/internal/pkg/auth/jwtx"

	"github.com/go-kratos/kratos/v2/errors"
)

func (s *RealWorldService) Login(ctx context.Context, req *v1.LoginRequest) (*v1.LoginResponse, error) {
	user := req.GetUser()
	email, password := user.GetEmail(), user.GetPassword()
	if email == "" || password == "" {
		return nil, errors.New(http.StatusUnprocessableEntity, "INVALID_ARGUMENT", "email or password is empty")
	}
	response, err := s.userUc.Login(ctx, email, password)
	if err != nil {
		return nil, err
	}
	return &v1.LoginResponse{User: response}, nil
}

func (s *RealWorldService) Register(ctx context.Context, req *v1.RegisterRequest) (*v1.RegisterResponse, error) {
	user := req.GetUser()
	username, email, password := user.GetUsername(), user.GetEmail(), user.GetPassword()
	if username == "" || email == "" || password == "" {
		return nil, errors.New(http.StatusUnprocessableEntity, "INVALID_ARGUMENT", "username, email or password is empty")
	}
	response, err := s.userUc.Register(ctx, username, email, password)
	if err != nil {
		return nil, err
	}
	return &v1.RegisterResponse{User: response}, nil
}

func (s *RealWorldService) GetUser(ctx context.Context, _ *v1.GetUserRequest) (*v1.GetUserResponse, error) {
	user, err := s.userUc.Get(ctx, jwtx.ExtractUserIdFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return &v1.GetUserResponse{User: user}, nil
}

func (s *RealWorldService) UpdateUser(ctx context.Context, req *v1.UpdateUserRequest) (*v1.UpdateUserResponse, error) {
	user, err := s.userUc.Update(ctx, jwtx.ExtractUserIdFromContext(ctx), req.GetUser())
	if err != nil {
		return nil, err
	}
	return &v1.UpdateUserResponse{User: user}, nil
}

func (s *RealWorldService) GetProfile(ctx context.Context, req *v1.GetProfileRequest) (*v1.GetProfileResponse, error) {
	profile, err := s.userUc.GetProfile(ctx, req.GetUsername(), jwtx.ExtractUserIdFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return &v1.GetProfileResponse{Profile: profile}, nil
}

func (s *RealWorldService) FollowUser(ctx context.Context, req *v1.FollowUserRequest) (*v1.FollowUserResponse, error) {
	profile, err := s.userUc.FollowUser(ctx, jwtx.ExtractUserIdFromContext(ctx), req.GetUsername())
	if err != nil {
		return nil, err
	}
	return &v1.FollowUserResponse{Profile: profile}, nil
}

func (s *RealWorldService) UnfollowUser(ctx context.Context, req *v1.UnfollowUserRequest) (*v1.UnfollowUserResponse, error) {
	profile, err := s.userUc.UnfollowUser(ctx, jwtx.ExtractUserIdFromContext(ctx), req.GetUsername())
	if err != nil {
		return nil, err
	}
	return &v1.UnfollowUserResponse{Profile: profile}, nil
}
