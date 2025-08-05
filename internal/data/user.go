package data

import (
	"context"
	"realworld-gokratos/internal/biz"

	"github.com/go-kratos/kratos/v2/errors"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string  `gorm:"size:50;unique;not null;comment:用户名"`
	Email    string  `gorm:"size:100;unique;not null;comment:邮箱"`
	Password string  `gorm:"size:255;not null;comment:密码哈希"`
	Bio      *string `gorm:"size:500;comment:个人简介"`
	Image    *string `gorm:"size:255;comment:头像URL"`
}

type UserFollow struct {
	gorm.Model
	UserID       uint `gorm:"not null;comment:用户ID"`
	FollowUserID uint `gorm:"not null;comment:关注用户ID"`
}

type UserFavorite struct {
	gorm.Model
	UserID    uint `gorm:"not null;comment:用户ID"`
	ArticleID uint `gorm:"not null;comment:收藏文章ID"`
}

type userRepo struct {
	data *Data
}

func NewUserRepo(data *Data) biz.UserRepo {
	return &userRepo{data: data}
}

func toUserBiz(u *User) *biz.User {
	if u == nil {
		return nil
	}
	user := &biz.User{
		ID:       u.ID,
		Username: u.Username,
		Email:    u.Email,
		Password: u.Password,
	}
	if u.Bio != nil {
		user.Bio = *u.Bio
	}
	if u.Image != nil {
		user.Image = *u.Image
	}
	return user
}

func (r *userRepo) Get(ctx context.Context, id uint) (*biz.User, error) {
	user := new(User)
	err := r.data.engine.WithContext(ctx).Where("id = ?", id).First(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("USER_NOT_FOUND", "user not found by id")
		}
		return nil, err
	}
	return toUserBiz(user), nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*biz.User, error) {
	user := new(User)
	err := r.data.engine.WithContext(ctx).Where("email = ?", email).First(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("USER_NOT_FOUND", "user not found by email")
		}
		return nil, err
	}
	return toUserBiz(user), nil
}

func (r *userRepo) GetByUsername(ctx context.Context, username string) (*biz.User, error) {
	user := new(User)
	err := r.data.engine.WithContext(ctx).Where("username = ?", username).First(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("USER_NOT_FOUND", "user not found by username")
		}
		return nil, err
	}
	return toUserBiz(user), nil
}

func (r *userRepo) Create(ctx context.Context, in *biz.User) (*biz.User, error) {
	user := &User{
		Username: in.Username,
		Email:    in.Email,
		Password: in.Password,
	}
	if in.Bio != "" {
		user.Bio = &in.Bio
	}
	if in.Image != "" {
		user.Image = &in.Image
	}
	if err := r.data.engine.WithContext(ctx).Create(user).Error; err != nil {
		return nil, err
	}
	return r.Get(ctx, user.ID)
}

func (r *userRepo) Update(ctx context.Context, in *biz.User) (*biz.User, error) {
	user := new(User)
	err := r.data.engine.WithContext(ctx).Where("id = ?", in.ID).First(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("USER_NOT_FOUND", "user not found by id")
		}
		return nil, err
	}

	user.Username = in.Username
	user.Email = in.Email
	user.Password = in.Password
	if in.Bio != "" {
		user.Bio = &in.Bio
	}
	if in.Image != "" {
		user.Image = &in.Image
	}

	err = r.data.engine.WithContext(ctx).Updates(user).Error
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, user.ID)
}

func (r *userRepo) IsFollowing(ctx context.Context, currentUserID, followUserID uint) bool {
	if currentUserID == 0 || followUserID == 0 || currentUserID == followUserID {
		return false
	}
	var count int64
	err := r.data.engine.WithContext(ctx).Model(&UserFollow{}).Where("user_id = ? AND follow_user_id = ?", currentUserID, followUserID).Count(&count).Error
	return count > 0 && err == nil
}

// GetProfile 获取关注用户的个人信息，currentUserID 是当前用户，用来判断当前用户是否关注了该用户
func (r *userRepo) GetProfile(ctx context.Context, followUserID, currentUserID uint) (*biz.Profile, error) {
	fu, err := r.Get(ctx, followUserID)
	if err != nil {
		return nil, err
	}
	profile := &biz.Profile{User: *fu}
	profile.Following = r.IsFollowing(ctx, currentUserID, fu.ID)
	return profile, nil
}

// GetProfileByUsername 获取用户的个人信息，currentUserID 是当前用户，用来判断当前用户是否关注了该用户
func (r *userRepo) GetProfileByUsername(ctx context.Context, followUsername string, currentUserID uint) (*biz.Profile, error) {
	fu, err := r.GetByUsername(ctx, followUsername)
	if err != nil {
		return nil, err
	}
	profile := &biz.Profile{User: *fu}
	profile.Following = r.IsFollowing(ctx, currentUserID, fu.ID)
	return profile, nil
}

// Follow 关注用户，并返回用户的个人信息
func (r *userRepo) Follow(ctx context.Context, currentUserID, followUserID uint) error {
	return r.data.engine.WithContext(ctx).Create(&UserFollow{UserID: currentUserID, FollowUserID: followUserID}).Error
}

// Unfollow 取消关注用户，并返回用户的个人信息
func (r *userRepo) Unfollow(ctx context.Context, currentUserID, followUserID uint) error {
	return r.data.engine.WithContext(ctx).Where("user_id = ? AND follow_user_id = ?", currentUserID, followUserID).Delete(&UserFollow{}).Error
}

func (r *userRepo) IsFavoring(ctx context.Context, currentUserID, articleID uint) bool {
	if currentUserID == 0 || articleID == 0 || currentUserID == articleID {
		return false
	}
	var count int64
	err := r.data.engine.WithContext(ctx).Model(&UserFavorite{}).Where("user_id = ? AND article_id = ?", currentUserID, articleID).Count(&count).Error
	return count > 0 && err == nil
}

func (r *userRepo) FavoriteCount(ctx context.Context, articleID uint) (int64, error) {
	var count int64
	err := r.data.engine.WithContext(ctx).Model(&UserFavorite{}).Where("article_id = ?", articleID).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *userRepo) Favorite(ctx context.Context, currentUserID, articleID uint) error {
	return r.data.engine.WithContext(ctx).Create(&UserFavorite{UserID: currentUserID, ArticleID: articleID}).Error
}

func (r *userRepo) Unfavorite(ctx context.Context, currentUserID, articleID uint) error {
	return r.data.engine.WithContext(ctx).Where("user_id = ? AND article_id = ?", currentUserID, articleID).Delete(&UserFavorite{}).Error
}
