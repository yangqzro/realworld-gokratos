package data

import (
	"context"

	"github.com/go-kratos/kratos/v2/errors"
	"gorm.io/gorm"
)

type UserFollowRepo interface {
	GetByUserID(ctx context.Context, userID uint) (*UserFollow, error)
	IsFollowing(ctx context.Context, userId, followUserID uint) bool
	Create(ctx context.Context, userID, followUserID uint) (*UserFollow, error)
	Delete(ctx context.Context, userID, followUserID uint) error
}

type userFollowRepo struct {
	data *Data
}

func NewUserFollowRepo(data *Data) UserFollowRepo {
	return &userFollowRepo{data: data}
}

func (r *userFollowRepo) GetByUserID(ctx context.Context, userID uint) (*UserFollow, error) {
	uf, err := gorm.G[UserFollow](r.data.engine).Where("user_id = ?", userID).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.NotFound("USER_FOLLOW_NOT_FOUND", "user follow not found by user id")
	}
	if err != nil {
		return nil, err
	}
	return &uf, nil
}

func (r *userFollowRepo) IsFollowing(ctx context.Context, userId, followUserID uint) bool {
	var count int64
	result := r.data.engine.Model(&UserFollow{}).Where("user_id = ? AND follow_user_id = ?", userId, followUserID).Count(&count)
	return result.Error == nil && count > 0
}

func (r *userFollowRepo) Create(ctx context.Context, userID, followUserID uint) (*UserFollow, error) {
	uf := &UserFollow{UserID: userID, FollowUserID: followUserID}
	if err := gorm.G[UserFollow](r.data.engine).Create(ctx, uf); err != nil {
		return nil, err
	}
	return uf, nil
}

func (r *userFollowRepo) Delete(ctx context.Context, userID, followUserID uint) error {
	_, err := gorm.G[UserFollow](r.data.engine).Where("user_id = ? AND follow_user_id = ?", userID, followUserID).Delete(ctx)
	return err
}
