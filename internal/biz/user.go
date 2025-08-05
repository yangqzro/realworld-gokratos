package biz

import (
	"context"
	"net/http"
	v1 "realworld-gokratos/api/realworld/v1"
	"realworld-gokratos/internal/conf"
	"realworld-gokratos/internal/pkg/auth/jwtx"
	"realworld-gokratos/internal/pkg/util"
	"strconv"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang-jwt/jwt/v5"
)

type User struct {
	ID        uint
	Username  string
	Email     string
	Password  string
	Bio       string
	Image     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Profile struct {
	User
	Following bool
}

type UserRepo interface {
	Get(ctx context.Context, id uint) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Create(ctx context.Context, in *User) (*User, error)
	Update(ctx context.Context, in *User) (*User, error)
	// currentUserID 或者 followUserID 不存在（即值为 0）时，返回 false
	IsFollowing(ctx context.Context, currentUserID, followUserID uint) bool
	GetProfile(ctx context.Context, followUserID, currentUserID uint) (*Profile, error)
	GetProfileByUsername(ctx context.Context, followUsername string, currentUserID uint) (*Profile, error)
	Follow(ctx context.Context, currentUserID, followUserID uint) error
	Unfollow(ctx context.Context, currentUserID, followUserID uint) error
	FavoriteCount(ctx context.Context, articleID uint) (int64, error)
	IsFavoring(ctx context.Context, currentUserID, articleID uint) bool
	Favorite(ctx context.Context, currentUserID, articleID uint) error
	Unfavorite(ctx context.Context, currentUserID, articleID uint) error
}

type UserUsecase struct {
	conf *conf.Server
	repo UserRepo
	log  *log.Helper
}

func NewUserUsecase(conf *conf.Server, repo UserRepo, logger log.Logger) *UserUsecase {
	return &UserUsecase{conf: conf, repo: repo, log: log.NewHelper(logger)}
}

func (uu *UserUsecase) Login(ctx context.Context, email, pwd string) (*v1.User, error) {
	user, err := uu.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if !util.VerifyPassword(user.Password, pwd) {
		return nil, errors.Unauthorized("INCORRECT_PASSWORD", "incorrect password")
	}

	token, err := jwtx.Generate(jwt.MapClaims{jwtx.Subject: strconv.FormatUint(uint64(user.ID), 10)}, uu.conf.GetAuth().GetSecret())
	if err != nil {
		return nil, err
	}

	return &v1.User{
		Username: user.Username,
		Email:    user.Email,
		Token:    token,
		Bio:      user.Bio,
		Image:    user.Image,
	}, nil
}

func (uu *UserUsecase) Register(ctx context.Context, username, email, password string) (*v1.User, error) {
	if u, err := uu.repo.GetByEmail(ctx, email); u != nil {
		return nil, errors.Conflict("USER_ALREADY_EXISTS", "user already exists").WithCause(err)
	} else if !errors.IsNotFound(err) {
		return nil, err
	}

	pwd, err := util.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user, err := uu.repo.Create(ctx, &User{Username: username, Email: email, Password: pwd})
	if err != nil {
		return nil, err
	}
	token, err := jwtx.Generate(jwt.MapClaims{jwtx.Subject: strconv.FormatUint(uint64(user.ID), 10)}, uu.conf.GetAuth().GetSecret())
	if err != nil {
		return nil, err
	}

	return &v1.User{
		Username: user.Username,
		Email:    user.Email,
		Token:    token,
		Bio:      user.Bio,
		Image:    user.Image,
	}, nil
}

func (uu *UserUsecase) Get(ctx context.Context, currentUserID uint) (*v1.User, error) {
	u, err := uu.repo.Get(ctx, currentUserID)
	if err != nil {
		return nil, err
	}
	return &v1.User{
		Username: u.Username,
		Email:    u.Email,
		Bio:      u.Bio,
		Image:    u.Image,
	}, nil
}

func (uu *UserUsecase) Update(ctx context.Context, currentUserID uint, user *v1.User) (*v1.User, error) {
	var password string
	if user.GetPassword() != "" {
		pwd, err := util.HashPassword(user.GetPassword())
		if err != nil {
			return nil, err
		}
		password = pwd
	}
	response, err := uu.repo.Update(ctx, &User{
		ID:       currentUserID,
		Username: user.GetUsername(),
		Email:    user.GetEmail(),
		Password: password,
		Bio:      user.GetBio(),
		Image:    user.GetImage(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.User{
		Username: response.Username,
		Email:    response.Email,
		Bio:      response.Bio,
		Image:    response.Image,
	}, nil
}

func (uu *UserUsecase) GetProfile(ctx context.Context, followUsername string, currentUserID uint) (*v1.Profile, error) {
	profile, err := uu.repo.GetProfileByUsername(ctx, followUsername, currentUserID)
	if err != nil {
		return nil, err
	}
	return &v1.Profile{
		Username:  profile.Username,
		Bio:       profile.Bio,
		Image:     profile.Image,
		Following: profile.Following,
	}, nil
}

func (uu *UserUsecase) FollowUser(ctx context.Context, currentUserID uint, followUsername string) (*v1.Profile, error) {
	profile, err := uu.repo.GetProfileByUsername(ctx, followUsername, currentUserID)
	if err != nil {
		return nil, err
	}
	if currentUserID == profile.ID {
		return nil, errors.New(http.StatusUnprocessableEntity, "INVALID_ARGUMENT", "can not follow self")
	}
	if err := uu.repo.Follow(ctx, currentUserID, profile.ID); err != nil {
		return nil, err
	}
	return &v1.Profile{
		Username:  profile.Username,
		Bio:       profile.Bio,
		Image:     profile.Image,
		Following: true,
	}, nil
}

func (uu *UserUsecase) UnfollowUser(ctx context.Context, currentUserID uint, followUsername string) (*v1.Profile, error) {
	profile, err := uu.repo.GetProfileByUsername(ctx, followUsername, currentUserID)
	if err != nil {
		return nil, err
	}
	if currentUserID == profile.ID {
		return nil, errors.New(http.StatusUnprocessableEntity, "INVALID_ARGUMENT", "can not unfollow self")
	}
	if err := uu.repo.Unfollow(ctx, currentUserID, profile.ID); err != nil {
		return nil, err
	}
	return &v1.Profile{
		Username:  profile.Username,
		Bio:       profile.Bio,
		Image:     profile.Image,
		Following: false,
	}, nil
}
