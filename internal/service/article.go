package service

import (
	"context"
	"net/http"
	v1 "realworld-gokratos/api/realworld/v1"
	"realworld-gokratos/internal/biz"
	"realworld-gokratos/internal/pkg/auth/jwtx"

	"github.com/go-kratos/kratos/v2/errors"
)

func (s *RealWorldService) ListArticles(ctx context.Context, req *v1.ListArticlesRequest) (*v1.ListArticlesResponse, error) {
	articles, err := s.articleUc.List(ctx, jwtx.ExtractUserIdFromContext(ctx), &biz.ArticleOptions{
		Author:    req.GetAuthor(),
		Tag:       req.GetTag(),
		Favorited: req.GetFavorited(),
		Limit:     int(req.GetLimit()),
		Offset:    int(req.GetOffset()),
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListArticlesResponse{Articles: articles, ArticlesCount: int32(len(articles))}, nil
}

func (s *RealWorldService) FeedArticles(ctx context.Context, req *v1.FeedArticlesRequest) (*v1.FeedArticlesResponse, error) {
	articles, err := s.articleUc.List(ctx, jwtx.ExtractUserIdFromContext(ctx), &biz.ArticleOptions{
		Limit:  int(req.GetLimit()),
		Offset: int(req.GetOffset()),
	})
	if err != nil {
		return nil, err
	}
	return &v1.FeedArticlesResponse{Articles: articles, ArticlesCount: int32(len(articles))}, nil
}

func (s *RealWorldService) GetArticle(ctx context.Context, req *v1.GetArticleRequest) (*v1.GetArticleResponse, error) {
	article, err := s.articleUc.Get(ctx, jwtx.ExtractUserIdFromContext(ctx), req.GetSlug())
	if err != nil {
		return nil, err
	}
	return &v1.GetArticleResponse{Article: article}, nil
}

func (s *RealWorldService) CreateArticle(ctx context.Context, req *v1.CreateArticleRequest) (*v1.CreateArticleResponse, error) {
	article := req.GetArticle()
	title, description, body := article.GetTitle(), article.GetDescription(), article.GetBody()
	if title == "" || description == "" || body == "" {
		return nil, errors.New(http.StatusUnprocessableEntity, "INVALID_ARGUMENT", "title, description or body is empty")
	}
	response, err := s.articleUc.Add(ctx, jwtx.ExtractUserIdFromContext(ctx), article)
	if err != nil {
		return nil, err
	}
	return &v1.CreateArticleResponse{Article: response}, nil
}

func (s *RealWorldService) UpdateArticle(ctx context.Context, req *v1.UpdateArticleRequest) (*v1.UpdateArticleResponse, error) {
	article := req.GetArticle()
	title, description, body := article.GetTitle(), article.GetDescription(), article.GetBody()
	if title == "" && description == "" && body == "" {
		return nil, errors.New(http.StatusUnprocessableEntity, "INVALID_ARGUMENT", "at least one of title, description or body is required")
	}
	response, err := s.articleUc.Update(ctx, jwtx.ExtractUserIdFromContext(ctx), req.GetSlug(), article)
	if err != nil {
		return nil, err
	}
	return &v1.UpdateArticleResponse{Article: response}, nil
}

func (s *RealWorldService) DeleteArticle(ctx context.Context, req *v1.DeleteArticleRequest) (*v1.DeleteArticleResponse, error) {
	err := s.articleUc.Delete(ctx, jwtx.ExtractUserIdFromContext(ctx), req.GetSlug())
	if err != nil {
		return nil, err
	}
	return &v1.DeleteArticleResponse{}, nil
}

func (s *RealWorldService) ListTags(ctx context.Context, _ *v1.ListTagsRequest) (*v1.ListTagsResponse, error) {
	tags, err := s.articleUc.ListTags(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.ListTagsResponse{Tags: tags}, nil
}

func (s *RealWorldService) FavoriteArticle(ctx context.Context, req *v1.FavoriteArticleRequest) (*v1.FavoriteArticleResponse, error) {
	article, err := s.articleUc.UserFavorite(ctx, jwtx.ExtractUserIdFromContext(ctx), req.GetSlug())
	if err != nil {
		return nil, err
	}
	return &v1.FavoriteArticleResponse{Article: article}, nil
}

func (s *RealWorldService) UnfavoriteArticle(ctx context.Context, req *v1.UnfavoriteArticleRequest) (*v1.UnfavoriteArticleResponse, error) {
	article, err := s.articleUc.UserUnfavorite(ctx, jwtx.ExtractUserIdFromContext(ctx), req.GetSlug())
	if err != nil {
		return nil, err
	}
	return &v1.UnfavoriteArticleResponse{Article: article}, nil
}
