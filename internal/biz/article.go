package biz

import (
	"context"
	v1 "realworld-gokratos/api/realworld/v1"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Article struct {
	ID          uint
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Slug        string
	Title       string
	Description string
	Body        string
	AuthorID    uint
	TagList     []string
}

type ArticleResponse struct {
	Article
	Author *User
}

type ArticleRepo interface {
	List(ctx context.Context, options *ArticleOptions) ([]*ArticleResponse, error)
	ListFeed(ctx context.Context, options *ArticleOptions) ([]*ArticleResponse, error)
	Get(ctx context.Context, id uint) (*ArticleResponse, error)
	GetIDBySlug(ctx context.Context, slug string) (uint, error)
	GetBySlug(ctx context.Context, slug string) (*ArticleResponse, error)
	Create(ctx context.Context, in *Article) (*ArticleResponse, error)
	UpdateBySlug(ctx context.Context, slug string, in *Article) (*ArticleResponse, error)
	DeleteBySlug(ctx context.Context, slug string) error
	ListTags(ctx context.Context) ([]string, error)
}

type ArticleUsecase struct {
	repo     ArticleRepo
	userRepo UserRepo
	log      *log.Helper
}

func NewArticleUsecase(repo ArticleRepo, userRepo UserRepo, logger log.Logger) *ArticleUsecase {
	return &ArticleUsecase{repo: repo, userRepo: userRepo, log: log.NewHelper(logger)}
}

func (au *ArticleUsecase) toV1ArticleResponse(ctx context.Context, currentUserID uint, article *ArticleResponse) (*v1.Article, error) {
	favoritesCount, err := au.userRepo.FavoriteCount(ctx, article.ID)
	if err != nil {
		return nil, err
	}
	return &v1.Article{
		Slug:           article.Slug,
		Title:          article.Title,
		Description:    article.Description,
		Body:           article.Body,
		TagList:        article.TagList,
		CreatedAt:      timestamppb.New(article.CreatedAt),
		UpdatedAt:      timestamppb.New(article.UpdatedAt),
		Favorited:      au.userRepo.IsFavoring(ctx, currentUserID, article.ID),
		FavoritesCount: int32(favoritesCount),
		Author: &v1.Profile{
			Username:  article.Author.Username,
			Bio:       article.Author.Bio,
			Image:     article.Author.Image,
			Following: au.userRepo.IsFollowing(ctx, currentUserID, article.Author.ID),
		},
	}, nil
}

func (au *ArticleUsecase) List(ctx context.Context, currentUserID uint, options *ArticleOptions) ([]*v1.Article, error) {
	articles, err := au.repo.List(ctx, options)
	if err != nil {
		return nil, err
	}
	responses := make([]*v1.Article, 0, len(articles))
	for i := range articles {
		resp, err := au.toV1ArticleResponse(ctx, currentUserID, articles[i])
		if err != nil {
			return nil, err
		}
		responses = append(responses, resp)
	}
	return responses, nil
}

func (au *ArticleUsecase) ListFeed(ctx context.Context, currentUserID uint, options *ArticleOptions) ([]*v1.Article, error) {
	articles, err := au.repo.ListFeed(ctx, options)
	if err != nil {
		return nil, err
	}
	responses := make([]*v1.Article, 0, len(articles))
	for i := range articles {
		resp, err := au.toV1ArticleResponse(ctx, currentUserID, articles[i])
		if err != nil {
			return nil, err
		}
		responses = append(responses, resp)
	}
	return responses, nil
}

func (au *ArticleUsecase) Get(ctx context.Context, currentUserID uint, slug string) (*v1.Article, error) {
	article, err := au.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	response, err := au.toV1ArticleResponse(ctx, currentUserID, article)
	if err != nil {
		return nil, err
	}
	return response, nil
}

func (au *ArticleUsecase) Add(ctx context.Context, currentUserID uint, article *v1.Article) (*v1.Article, error) {
	response, err := au.repo.Create(ctx, &Article{
		Slug:        article.GetSlug(),
		Title:       article.GetTitle(),
		Description: article.GetDescription(),
		Body:        article.GetBody(),
		AuthorID:    currentUserID,
		TagList:     article.GetTagList(),
	})
	if err != nil {
		return nil, err
	}
	return au.toV1ArticleResponse(ctx, currentUserID, response)
}

func (au *ArticleUsecase) Update(ctx context.Context, currentUserID uint, slug string, article *v1.Article) (*v1.Article, error) {
	response, err := au.repo.UpdateBySlug(ctx, slug, &Article{
		Slug:        article.GetSlug(),
		Title:       article.GetTitle(),
		Description: article.GetDescription(),
		Body:        article.GetBody(),
		TagList:     article.GetTagList(),
	})
	if err != nil {
		return nil, err
	}
	return au.toV1ArticleResponse(ctx, currentUserID, response)
}

func (au *ArticleUsecase) Delete(ctx context.Context, currentUserID uint, slug string) error {
	article, err := au.repo.GetBySlug(ctx, slug)
	if err != nil {
		return err
	}
	if article.AuthorID == currentUserID {
		return errors.Forbidden("FORBIDDEN", "you can only delete your own articles")
	}
	return au.repo.DeleteBySlug(ctx, slug)
}

func (au *ArticleUsecase) UserFavorite(ctx context.Context, currentUserID uint, slug string) (*v1.Article, error) {
	article, err := au.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if err := au.userRepo.Favorite(ctx, currentUserID, article.ID); err != nil {
		return nil, err
	}
	return au.toV1ArticleResponse(ctx, currentUserID, article)
}

func (au *ArticleUsecase) UserUnfavorite(ctx context.Context, currentUserID uint, slug string) (*v1.Article, error) {
	article, err := au.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if err := au.userRepo.Unfavorite(ctx, currentUserID, article.ID); err != nil {
		return nil, err
	}
	return au.toV1ArticleResponse(ctx, currentUserID, article)
}

func (au *ArticleUsecase) ListTags(ctx context.Context) ([]string, error) {
	return au.repo.ListTags(ctx)
}
